# -*- coding: utf-8 -*-
"""
TencentBlueKing is pleased to support the open source community by making 蓝鲸智云-节点管理(BlueKing-BK-NODEMAN) available.
Copyright (C) 2017-2022 THL A29 Limited, a Tencent company. All rights reserved.
Licensed under the MIT License (the "License"); you may not use this file except in compliance with the License.
You may obtain a copy of the License at https://opensource.org/licenses/MIT
Unless required by applicable law or agreed to in writing, software distributed under the License is distributed on
an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the License for the
specific language governing permissions and limitations under the License.
"""

import argparse
import copy
import hmac
import json
import os
import socket
import sys
import threading
import time
import urllib.error
import urllib.request
from contextvars import ContextVar
from functools import lru_cache
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import six
from jinja2 import nodes
from jinja2.sandbox import SandboxedEnvironment as Environment

"""
jinja2渲染相关的公共函数
"""

BACKEND_FUNCTION_TIMEOUT_SECONDS = 30
BACKEND_ERROR_DETAIL_LIMIT = 1024
# Bypass environment HTTP proxies when calling the loopback backend server.
_NO_PROXY_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


class BackendFunctionError(Exception):
    """Raised when a backend template function call fails during rendering."""


class RenderLimitError(Exception):
    """A limit violation must never fall back to the unrendered template."""


class RenderBudget:
    def __init__(self, limits):
        self.deadline = time.monotonic() + limits["RenderTimeoutSeconds"]
        self.iterations = limits["MaxLoopIterations"]
        self.output_bytes = limits["MaxOutputSizeMB"] * 1024 * 1024

    def remaining_time(self):
        remaining = self.deadline - time.monotonic()
        if remaining <= 0:
            raise RenderLimitError("render timeout exceeded")
        return remaining

    def collect(self, chunks):
        parts = []
        for chunk in chunks:
            self.remaining_time()
            self.output_bytes -= len(chunk.encode("utf-8"))
            if self.output_bytes < 0:
                raise RenderLimitError("render output size exceeded")
            parts.append(chunk)
        self.remaining_time()
        return "".join(parts)


# Compiled templates are cached across threads; counters belong to the active render.
_active_budget = ContextVar("render_budget", default=None)


def check_iteration():
    budget = _active_budget.get()
    if budget is not None:
        budget.remaining_time()
        budget.iterations -= 1
        if budget.iterations < 0:
            raise RenderLimitError("loop iteration limit exceeded")
    return True


def check_depth(value, remaining):
    if not isinstance(value, (dict, list)):
        return
    if remaining <= 0:
        raise RenderLimitError("context nesting depth exceeded")
    for child in value.values() if isinstance(value, dict) else value:
        check_depth(child, remaining - 1)


@lru_cache(maxsize=256)
def compile_template(data):
    env = Environment()
    env.check_iteration = check_iteration
    tree = env.parse(data)
    for loop in tree.find_all(nodes.For):
        # Use an environment attribute so a template variable cannot shadow the check.
        check = nodes.Call(
            nodes.EnvironmentAttribute("check_iteration"), [], [], None, None
        )
        if loop.test is not None:
            # Count candidates before filtering, including ones that produce no output.
            loop.test = nodes.And(check, loop.test).set_lineno(loop.lineno)
        else:
            loop.body.insert(0, nodes.ExprStmt(check).set_lineno(loop.lineno))
    return env.from_string(tree)


def find_element(element, dict_data):
    """
    根据路径字符串获取字典定义的嵌套key的值
    :param element: 路径字符串，格式 a.b.c.d
    :param dict_data: 字典数据
    :return: value
    """
    keys = element.split(".")
    rv = dict_data
    for key in keys:
        rv = rv[key]
    return rv


def _call_backend_function(
    function_name,
    payload,
    backend_base_url,
    token,
    tenant_id,
    request_id="",
    traceparent="",
    tracestate="",
    baggage="",
):
    if not backend_base_url or not token:
        raise BackendFunctionError(
            f"{function_name} backend endpoint is not configured"
        )
    if not tenant_id:
        raise BackendFunctionError(f"{function_name} requires a trusted tenant id")

    try:
        encoded_payload = json.dumps(payload).encode("utf-8")
    except (TypeError, ValueError) as exc:
        raise BackendFunctionError(
            f"{function_name} invalid request payload: {exc}"
        ) from exc

    url = f"{backend_base_url}/jinja2x/functions/{function_name}"
    headers = {
        "Content-Type": "application/json",
        "Authorization": token,
        "X-Bk-Tenant-Id": tenant_id,
    }
    if request_id:
        headers["X-Request-Id"] = request_id
    if traceparent:
        headers["traceparent"] = traceparent
    if tracestate:
        headers["tracestate"] = tracestate
    if baggage:
        headers["baggage"] = baggage

    req = urllib.request.Request(
        url, data=encoded_payload, headers=headers, method="POST"
    )
    try:
        budget = _active_budget.get()
        timeout = BACKEND_FUNCTION_TIMEOUT_SECONDS
        if budget is not None:
            timeout = min(timeout, budget.remaining_time())
        with _NO_PROXY_OPENER.open(req, timeout=timeout) as resp:
            raw_body = resp.read().decode("utf-8")
        if budget is not None:
            budget.remaining_time()
    except urllib.error.HTTPError as exc:
        err_detail = ""
        try:
            err_detail = exc.read(BACKEND_ERROR_DETAIL_LIMIT).decode(
                "utf-8", errors="replace"
            )
        except Exception:
            pass
        raise BackendFunctionError(
            f"{function_name} backend returned HTTP {exc.code}: {err_detail}"
        ) from exc
    except (urllib.error.URLError, OSError, ValueError) as exc:
        raise BackendFunctionError(f"{function_name} request failed: {exc}") from exc

    try:
        body = json.loads(raw_body)
    except ValueError as exc:
        raise BackendFunctionError(
            f"{function_name} invalid JSON response: {exc}"
        ) from exc

    if not isinstance(body, dict) or body.get("code") != 0:
        detail = str(body)[:BACKEND_ERROR_DETAIL_LIMIT]
        raise BackendFunctionError(f"{function_name} backend error: {detail}")

    return body.get("data")


def make_get_hosts_by_node(
    backend_base_url,
    token,
    tenant_id,
    request_id="",
    traceparent="",
    tracestate="",
    baggage="",
):
    """
    Build a per-request get_hosts_by_node template function bound to trusted request headers.
    """
    cache = {}

    def get_hosts_by_node(config_hosts):
        if not config_hosts:
            return []
        if not isinstance(config_hosts, list) or not all(
            isinstance(item, dict) for item in config_hosts
        ):
            raise BackendFunctionError("get_hosts_by_node expects a list of node dicts")

        first = config_hosts[0]
        # Form D: static IP pass-through without calling backend.
        if not first.get("bk_host_id") and first.get("ip"):
            return sorted(
                copy.deepcopy(config_hosts),
                key=lambda _inst: str(_inst.get("ip") or ""),
            )

        try:
            cache_key = json.dumps(config_hosts, sort_keys=True, separators=(",", ":"))
        except (TypeError, ValueError) as exc:
            raise BackendFunctionError(
                f"get_hosts_by_node invalid nodes argument: {exc}"
            ) from exc

        if cache_key in cache:
            return copy.deepcopy(cache[cache_key])

        hosts = _call_backend_function(
            "get_hosts_by_node",
            {"nodes": config_hosts},
            backend_base_url=backend_base_url,
            token=token,
            tenant_id=tenant_id,
            request_id=request_id,
            traceparent=traceparent,
            tracestate=tracestate,
            baggage=baggage,
        )
        if hosts is None:
            hosts = []
        if not isinstance(hosts, list):
            raise BackendFunctionError("get_hosts_by_node response data must be a list")

        cache[cache_key] = copy.deepcopy(hosts)
        return hosts

    return get_hosts_by_node


def nested_render_data(data, context, extra_globals=None):
    """
    递归渲染字典中的模板字符串
    """
    if isinstance(data, six.string_types):
        if "{{" not in data and "{%" not in data:
            # 无 jinja 占位符或控制块，直接跳过
            return data
        render_ctx = context
        if extra_globals:
            if not isinstance(context, dict):
                raise TypeError("render context must be a dict")
            render_ctx = dict(context)
            render_ctx.update(extra_globals)
        try:
            template = compile_template(data)
            budget = _active_budget.get()
            if budget is None:
                return template.render(render_ctx)
            budget.remaining_time()
            return budget.collect(template.generate(render_ctx))
        except (BackendFunctionError, RenderLimitError):
            raise
        except Exception:
            # Preserve the original template on ordinary rendering errors.
            return data
    elif isinstance(data, dict):
        if "$for" in data and "$item" in data and "$body" in data:
            # 循环动态变量解析
            data_list = []
            # 提取列表变量
            for_list = find_element(data["$for"], context)

            for item in for_list:
                # 临时设置上下文
                context[data["$item"]] = item
                # 深拷贝一次，防止原始模板被修改
                body_data = copy.deepcopy(data["$body"])
                data_list.append(
                    nested_render_data(body_data, context, extra_globals=extra_globals)
                )
                # 恢复上下文
                context.pop(data["$item"])
            return data_list

        for key, value in data.items():
            data[key] = nested_render_data(value, context, extra_globals=extra_globals)
    elif isinstance(data, list):
        for index, value in enumerate(data):
            data[index] = nested_render_data(
                value, context, extra_globals=extra_globals
            )
    return data


def load_template_file(template_path):
    """
    加载模板文件
    :param template_path: 模板文件路径
    :return: 模板内容
    """
    try:
        template_file = Path(template_path)
        if not template_file.exists():
            raise FileNotFoundError(f"Template file not found: {template_path}")

        return template_file.read_text(encoding="utf-8")
    except Exception as e:
        print(f"Failed to load template file: {e}", file=sys.stderr)
        sys.exit(1)


def load_context_file(context_path):
    """
    加载上下文文件（支持 JSON 格式）
    :param context_path: 上下文文件路径
    :return: 上下文字典
    """
    try:
        context_file = Path(context_path)
        if not context_file.exists():
            raise FileNotFoundError(f"Context file not found: {context_path}")

        content = context_file.read_text(encoding="utf-8")

        # 尝试解析为 JSON
        try:
            return json.loads(content)
        except json.JSONDecodeError as e:
            # 如果不是 JSON，尝试作为 Python 字面量解析（兼容原有的示例数据）
            try:
                import ast

                return ast.literal_eval(content)
            except (ValueError, SyntaxError):
                raise ValueError(
                    f"Context file is not valid JSON or Python literal: {e}"
                )

    except Exception as e:
        print(f"Failed to load context file: {e}", file=sys.stderr)
        sys.exit(1)


def save_output_file(output_path, content):
    """
    保存渲染结果到文件
    :param output_path: 输出文件路径
    :param content: 渲染内容
    """
    try:
        output_file = Path(output_path)
        output_file.parent.mkdir(parents=True, exist_ok=True)
        output_file.write_text(content, encoding="utf-8")
        print(f"Rendered template saved to: {output_path}", file=sys.stderr)
    except Exception as e:
        print(f"Failed to save output file: {e}", file=sys.stderr)
        sys.exit(1)


class RenderHandler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *args):
        pass

    def setup(self):
        self.request.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
        super().setup()
        self.connection.settimeout(60)

    def respond(self, status, data):
        body = json.dumps(data).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def authorized(self):
        return hmac.compare_digest(
            self.headers.get("Authorization", "").encode("utf-8"),
            self.server.token,
        )

    def do_GET(self):
        if not self.authorized():
            self.send_error(403)
            return
        if self.path != "/healthz":
            self.send_error(404)
            return
        self.respond(200, {})

    def do_POST(self):
        if not self.authorized():
            self.send_error(403)
            return
        if self.path != "/render":
            self.send_error(404)
            return
        try:
            length = int(self.headers["Content-Length"])
            if length < 0:
                raise ValueError("invalid content length")
            limits = self.server.limits
            if length > limits["MaxRequestSizeMB"] * 1024 * 1024:
                self.close_connection = (
                    True  # Do not reuse a connection with an unread body.
                )
                self.respond(413, {"error": "render request size exceeded"})
                return
            budget = RenderBudget(limits)
            request = json.loads(self.rfile.read(length))
            template = request["template"]
            if (
                len(template.encode("utf-8"))
                > limits["MaxTemplateSizeMB"] * 1024 * 1024
            ):
                raise RenderLimitError("template size exceeded")
            template = template.replace("\r\n", "\n").replace("\r", "\n")
            context = request["context"]
            if not isinstance(context, dict):
                raise TypeError("context must be a dict")
            check_depth(context, limits["MaxNestedDepth"])
            budget.remaining_time()
            extra_globals = {
                "get_hosts_by_node": make_get_hosts_by_node(
                    backend_base_url=getattr(self.server, "backend_base_url", ""),
                    token=self.server.token.decode("utf-8"),
                    tenant_id=self.headers.get("X-Bk-Tenant-Id", ""),
                    request_id=self.headers.get("X-Request-Id", ""),
                    traceparent=self.headers.get("traceparent", ""),
                    tracestate=self.headers.get("tracestate", ""),
                    baggage=self.headers.get("baggage", ""),
                )
            }
            token = _active_budget.set(budget)
            try:
                result = nested_render_data(
                    template, context, extra_globals=extra_globals
                )
            finally:
                _active_budget.reset(token)
            # Plain text and ordinary template errors skip streamed generation.
            budget.remaining_time()
            if len(result.encode("utf-8")) > limits["MaxOutputSizeMB"] * 1024 * 1024:
                raise RenderLimitError("render output size exceeded")
        except RenderLimitError as exc:
            self.respond(422, {"error": str(exc)})
            return
        except RecursionError:
            self.respond(422, {"error": "context nesting depth exceeded"})
            return
        except BackendFunctionError as exc:
            self.respond(502, {"error": str(exc)})
            return
        except (ValueError, TypeError, KeyError, AttributeError):
            self.send_error(400)
            return
        self.respond(200, {"result": result})


def serve(start_port, end_port):
    token = os.environ.pop("JINJA2_SERVER_TOKEN").encode("utf-8")
    if not token:
        raise ValueError("missing server token")
    limits = json.loads(os.environ.pop("JINJA2_RENDER_LIMITS"))
    backend_base_url = os.environ.pop("JINJA2_BACKEND_BASE_URL", "").rstrip("/")
    for port in range(start_port, end_port + 1):
        try:
            server = ThreadingHTTPServer(("127.0.0.1", port), RenderHandler)
        except OSError:
            continue
        with server:
            server.token = token
            server.limits = limits
            server.backend_base_url = backend_base_url

            # The Go parent owns stdin; EOF also detects an unexpected parent exit.
            def wait_for_parent():
                sys.stdin.buffer.read()
                server.shutdown()

            threading.Thread(target=wait_for_parent, daemon=True).start()
            print(port, flush=True)
            server.serve_forever()
        return
    raise RuntimeError("no available port in configured range")


def main():
    """
    主函数，支持命令行参数
    """
    parser = argparse.ArgumentParser(
        description="Jinja2 Template Renderer - Render Jinja2 templates with context data",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
  # Render template with context and save to file
  python jinjia2.py template.yaml context.json output.yaml

  # Render template with context and print to stdout
  python jinjia2.py template.yaml context.json

  # Use with JSON context data
  python jinjia2.py config.yaml data.json result.yaml
        """,
    )

    # 支持位置参数或选项参数
    parser.add_argument("template", nargs="?", help="Input Jinja2 template file path")
    parser.add_argument(
        "context", nargs="?", help="Input context file path (JSON format)"
    )
    parser.add_argument(
        "output",
        nargs="?",
        help="Output file path (optional, prints to stdout if not specified)",
    )
    parser.add_argument(
        "-t", "--template", dest="template_file", help="Input Jinja2 template file path"
    )
    parser.add_argument(
        "-c",
        "--context",
        dest="context_file",
        help="Input context file path (JSON format)",
    )
    parser.add_argument("-o", "--output", dest="output_file", help="Output file path")

    parser.add_argument("--verbose", action="store_true")
    parser.add_argument(
        "--serve", nargs=2, type=int, metavar=("START_PORT", "END_PORT")
    )
    args = parser.parse_args()
    if args.serve:
        serve(*args.serve)
        return

    # 确定文件路径（优先使用选项参数）
    template_path = args.template_file or args.template
    context_path = args.context_file or args.context
    output_path = args.output_file or args.output

    # 检查必需参数
    if not template_path or not context_path:
        parser.error(
            "Both template and context files are required. Use positional arguments or -t/-c options."
        )

    # 加载模板文件
    if args.verbose:
        print(f"Loading template from: {template_path}", file=sys.stderr)
    template_content = load_template_file(template_path)

    # 加载上下文文件
    if args.verbose:
        print(f"Loading context from: {context_path}", file=sys.stderr)
    context_data = load_context_file(context_path)

    # 渲染模板
    if args.verbose:
        print("Rendering template...", file=sys.stderr)

    rendered_result = nested_render_data(template_content, context_data)

    # 输出结果
    if output_path:
        # 保存到文件
        save_output_file(output_path, rendered_result)
    else:
        # 输出到标准输出
        print(rendered_result)


if __name__ == "__main__":
    main()
