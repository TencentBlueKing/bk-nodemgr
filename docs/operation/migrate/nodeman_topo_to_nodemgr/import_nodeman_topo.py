# -*- coding: utf-8 -*-
"""
TencentBlueKing is pleased to support the open source community by making
蓝鲸智云 - 节点管理 (BlueKing - Node Management) available.
Copyright (C) Tencent. All rights reserved.
Licensed under the MIT License (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at http://opensource.org/licenses/MIT
Unless required by applicable law or agreed to in writing,
software distributed under the License is distributed on
an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
either express or implied. See the License for the
specific language governing permissions and limitations under the License.

We undertake not to change the open source license (MIT license) applicable

to the current version of the project delivered to anyone in the future.
"""

import argparse
import json
import re
import sys
import time
import typing
import urllib.error
import urllib.request

TENANT_ID_PATTERN = re.compile(r"^[a-z][a-z0-9-]{1,30}[a-z0-9]$")
DIRECT_NETWORKAREA_ID = 0
# 管控单元 generation 只接受 2（types.Generation2）；0 是 GenerationAll 占位，1 已被 types.Generation.Validate 禁用
GENERATION_NODE_V2 = 2
# 迁移产物的名称统一带后缀，便于在 nodemgr 控制台与人工创建的对象区分（名称本身没有唯一约束）
MIGRATED_NAME_SUFFIX = "[migrated]"
DEFAULT_NETWORKUNIT_NAME = "default" + MIGRATED_NAME_SUFFIX
# node_role=blank 表示主机上既没有 Agent 也没有 Proxy（types.NodeRoleBlank），assign 必然被服务端拒绝
BLANK_NODE_ROLE = "blank"
DEFAULT_POLL_INTERVAL_SECS = 5
DEFAULT_POLL_TIMEOUT_SECS = 1800
TERMINAL_WORKFLOW_STATUSES = ("success", "failed", "partial_failed")
# networkunit/list 的 Page 协议没有 sort 字段（proto/backend/api/v3/common.proto），
# 结果顺序由 mongo 返回顺序决定。因此取足够大的单页，再在脚本侧显式判定数量。
NETWORKUNIT_LIST_PAGE_LIMIT = 100


def log_to_stderr(message: str) -> None:
    """输出迁移日志到 stderr。"""
    print(message, file=sys.stderr)


def migrated_access_point_name(ap_id: int) -> str:
    """按 nodeman 的 ap_id 生成迁移后 AccessPoint 名称，保留溯源线索。"""
    return "AP-%d%s" % (ap_id, MIGRATED_NAME_SUFFIX)


class SkipNetworkUnitError(Exception):
    """该 NetworkArea 下已有非直连管控单元但状态不明确（多个并存或 links 被改动），跳过该 Cloud 的后续步骤。

    这类情况不是失败：已有对象不需要也无法由脚本重复创建，但脚本也无法判断该复用哪一个，
    因此只把现状记入汇总，交由人工确认，不影响其他 Cloud 的处理。
    """

    def __init__(self, bk_networkarea_id: int, reason: str) -> None:
        super().__init__(reason)
        self.bk_networkarea_id = bk_networkarea_id


class ApiError(Exception):
    """nodemgr 业务接口（经网关）返回非成功 code 时抛出。"""

    def __init__(self, path: str, response: typing.Dict[str, typing.Any]) -> None:
        self.path = path
        self.response = response
        error = response.get("error") or {}
        # 权限不足时响应只有 code + permission + request_id，没有 message 字段，
        # 此时把 IAM 的申请链接与缺失动作一并暴露出来，否则调用方只能看到 unknown error。
        message = error.get("message") or response.get("message") or self.permission_hint()
        # error.message 只是错误码的通用描述（如 invalid parameter），具体校验原因在 error.details 里
        details = [detail.get("message") for detail in error.get("details") or [] if detail.get("message")]
        if details:
            message = "%s: %s" % (message, "; ".join(details))
        super().__init__(f"{path} failed: code={response.get('code')} message={message}")

    def permission_hint(self) -> str:
        """把响应中的 permission 字段转成可读的权限不足提示。"""
        permission = self.response.get("permission") or {}
        if not permission:
            return "unknown error, request_id=%s" % self.response.get("request_id")

        actions = [action.get("id") for action in permission.get("actions") or [] if action.get("id")]
        parts = ["permission denied, system=%s" % permission.get("system")]
        if actions:
            parts.append("actions=%s" % ",".join(actions))
        if permission.get("apply_url"):
            parts.append("apply_url=%s" % permission["apply_url"])
        parts.append("request_id=%s" % self.response.get("request_id"))
        return "; ".join(parts)


def build_auth_header(app_code: str, app_secret: str, username: str) -> str:
    """构造网关鉴权头 X-Bkapi-Authorization 的取值。"""
    return json.dumps(
        {"bk_app_code": app_code, "bk_app_secret": app_secret, "bk_username": username},
        separators=(",", ":"),
    )


class ApiClient(object):
    """nodemgr /api/v3 业务接口的最小封装（仅标准库 urllib）。

    请求经蓝鲸 API 网关转发：网关以 X-Bkapi-Authorization 校验应用身份，
    再以 X-Bkapi-JWT 把用户信息传给 backend basic server。--apigw-base 需指向
    网关中 nodemgr 的环境地址，例如 https://bkapi.example.com/api/nodemgr/prod。
    """

    def __init__(
        self, apigw_base: str, app_code: str, app_secret: str, username: str, tenant_id: str, debug: bool = False
    ) -> None:
        self.apigw_base = apigw_base.rstrip("/")
        self.tenant_id = tenant_id
        self.username = username
        self.debug = debug
        self.headers = {
            "Content-Type": "application/json",
            "X-Bkapi-Authorization": build_auth_header(app_code, app_secret, username),
            "X-Bk-Tenant-Id": tenant_id,
        }

    def post(self, path: str, body: typing.Dict[str, typing.Any]) -> typing.Dict[str, typing.Any]:
        """向 nodemgr 发起一次 POST 请求，返回解析后的响应体，非成功 code 抛出 ApiError。"""
        url = self.apigw_base + path
        data = json.dumps(body).encode("utf-8")
        if self.debug:
            log_to_stderr(
                "[debug] POST %s tenant_id=%s username=%s\n[debug] request: %s"
                % (url, self.tenant_id, self.username, json.dumps(body, ensure_ascii=False))
            )
        request = urllib.request.Request(url, data=data, headers=self.headers, method="POST")
        try:
            with urllib.request.urlopen(request, timeout=30) as resp:
                payload = json.loads(resp.read().decode("utf-8"))
        except urllib.error.HTTPError as err:
            raw = err.read().decode("utf-8", "replace")
            try:
                payload = json.loads(raw)
            except ValueError:
                raise ApiError(path, {"code": err.code, "message": f"HTTP {err.code}: {raw[:500]}"})
        if self.debug:
            log_to_stderr("[debug] response: %s" % json.dumps(payload, ensure_ascii=False))
        if payload.get("code") != 0:
            raise ApiError(path, payload)
        return payload

    def networkarea_get(self, bk_networkarea_id: int) -> typing.Dict[str, typing.Any]:
        """按 ID 查询管控区域，用于校验目标 NetworkArea 已同步。"""
        return self.post("/api/v3/topo/networkarea/get", {"bk_networkarea_id": bk_networkarea_id})["data"]

    def networkunit_list(self, bk_networkarea_id: int, is_direct: bool) -> typing.List[typing.Dict[str, typing.Any]]:
        """按管控区域与 is_direct 查询管控单元列表（单页上限 NETWORKUNIT_LIST_PAGE_LIMIT）。"""
        body = {
            "page": {"offset": 0, "limit": NETWORKUNIT_LIST_PAGE_LIMIT},
            "exact_include_conditions": {"bk_networkarea_id": [bk_networkarea_id], "is_direct": [is_direct]},
        }
        return self.post("/api/v3/topo/networkunit/list", body)["data"]["items"]

    def networkunit_get(self, bk_networkunit_id: int) -> typing.Dict[str, typing.Any]:
        """按 ID 查询管控单元详情（含完整 AccessPoint 对象列表）。"""
        return self.post("/api/v3/topo/networkunit/get", {"bk_networkunit_id": bk_networkunit_id})["data"]

    def networkunit_update_accesspoints(self, networkunit: typing.Dict[str, typing.Any]) -> None:
        """整体回传管控单元详情，更新其 accesspoints 字段。"""
        body = {"networkunit": networkunit, "fields": {"accesspoints": True}}
        self.post("/api/v3/topo/networkunit/update", body)

    def networkunit_create(
        self, bk_networkarea_id: int, links: typing.Dict[str, typing.Any]
    ) -> int:
        """创建非直连管控单元，返回新建的 bk_networkunit_id。"""
        body = {
            "bk_networkunit_name": DEFAULT_NETWORKUNIT_NAME,
            "bk_networkarea_id": bk_networkarea_id,
            "is_direct": False,
            "links": links,
            # generation 必填且只接受 2：0 是 GenerationAll 占位、1 已在 types.Generation.Validate 中禁用
            "generation": GENERATION_NODE_V2,
        }
        return self.post("/api/v3/topo/networkunit/create", body)["data"]["bk_networkunit_id"]

    def host_states(self, bk_host_ids: typing.List[int]) -> typing.Dict[int, typing.Dict[str, typing.Any]]:
        """批量查询主机的业务 ID、管控单元归属与节点角色，用于幂等跳过、blank 角色预检与 assign 前置校验。

        只返回当前租户下真实存在的主机；调用方必须把"返回结果里没有"当作"本租户看不到"处理，
        不能默认成"未归属"。
        """
        if not bk_host_ids:
            return {}
        body = {
            "page": {"offset": 0, "limit": len(bk_host_ids)},
            "exact_include_conditions": {"bk_host_id": bk_host_ids},
        }
        items = self.post("/api/v3/topo/host/list", body)["data"]["items"]
        return {
            item["bk_host_id"]: {
                "biz_id": (item.get("info") or {}).get("bk_biz_id", 0),
                # -1 是服务端对"尚无 HostDynamic 记录"的约定值（见 types.NewBlankNodeDynamic）
                "networkunit_id": (item.get("info") or {}).get("bk_networkunit_id", -1),
                "node_role": (item.get("state") or {}).get("node_role", ""),
            }
            for item in items
        }

    def agent_assign_unit_multi(self, bk_host_ids: typing.List[int], bk_networkunit_id: int) -> typing.Dict[str, typing.Any]:
        """批量把 Agent 主机 assign 到目标管控单元（同步接口）。"""
        body = {"items": [{"bk_host_id": bk_host_ids, "bk_networkunit_id": bk_networkunit_id}]}
        return self.post("/api/v3/node/agent/assign_unit_multi", body)["data"]

    def proxy_assign_unit_multi(self, bk_host_ids: typing.List[int], bk_networkunit_id: int) -> typing.Dict[str, typing.Any]:
        """批量把 Proxy 主机 assign 到目标管控单元（异步 workflow，返回 workflow_id）。"""
        body = {"items": [{"bk_host_id": bk_host_ids, "bk_networkunit_id": bk_networkunit_id}]}
        return self.post("/api/v3/node/proxy/assign_unit_multi", body)["data"]

    def workflow_statuses(self, workflow_ids: typing.List[str]) -> typing.Dict[str, str]:
        """批量查询 workflow 当前状态。"""
        if not workflow_ids:
            return {}
        body = {
            "page": {"offset": 0, "limit": len(workflow_ids)},
            "exact_include_conditions": {"workflow_id": workflow_ids},
        }
        items = self.post("/api/v3/node/workflow/list", body)["data"]["items"]
        return {item["workflow_id"]: item.get("status", "") for item in items}


def endpoints_equal(left: typing.Dict[str, typing.List[str]], right: typing.Dict[str, typing.Any]) -> bool:
    """按 cluster/file/data 三组地址（忽略顺序）比较两个 AccessPoint 的端点内容是否完全一致。"""
    for channel in ("cluster", "file", "data"):
        if sorted((left.get(channel) or [])) != sorted((right.get(channel) or [])):
            return False
    return True


class Migrator(object):
    """按 export_nodeman_topo.py 产出的 JSON，调用 nodemgr API 完成拓扑创建与 Agent/Proxy assign。"""

    def __init__(self, client: ApiClient, tenant_id: str, dry_run: bool) -> None:
        self.client = client
        self.tenant_id = tenant_id
        self.dry_run = dry_run
        self.ap_cache: typing.Dict[int, int] = {}  # nodeman ap_id -> nodemgr accesspoint_id
        self.report: typing.Dict[str, typing.Any] = {
            "network_units": [], "agent_assign": [], "proxy_assign": [], "workflows": [],
            # blank 角色主机不是失败项，但必须出现在汇总里，避免"看起来全部 assign 成功"的误判
            "skipped_blank_hosts": [],
            # 当前租户下查不到或没有业务 ID 的主机：服务端无法为其做业务鉴权，只能跳过并人工确认
            "skipped_invisible_hosts": [],
            # 已有非直连管控单元但状态不明确而跳过的 Cloud：不是失败，但必须出现在汇总里
            "skipped_network_units": [], "failures": [],
        }

    def find_direct_unit_id(self) -> int:
        """定位已存在的 defaultDirectUnit，不存在则直接报错终止。"""
        items = self.client.networkunit_list(DIRECT_NETWORKAREA_ID, True)
        if not items:
            raise RuntimeError(
                "defaultDirectUnit not found under bk_networkarea_id=0; "
                "ensure networkUnit.defaultDirectUnit is deployed before running this script"
            )
        if len(items) > 1:
            unit_ids = [item["bk_networkunit_id"] for item in items]
            raise RuntimeError(
                f"multiple direct networkunits found under bk_networkarea_id=0: {unit_ids}; "
                "expected exactly one defaultDirectUnit, resolve manually before running this script"
            )
        return items[0]["bk_networkunit_id"]

    def ensure_access_point(
        self, direct_unit_id: int, ap_id: int, endpoints: typing.Dict[str, typing.List[str]]
    ) -> typing.Optional[int]:
        """在 defaultDirectUnit 下查找内容一致的 AccessPoint，不存在则追加创建，返回其 accesspoint_id。

        dry-run 下不实际创建，返回 None 表示"真实执行时才会产生"，避免用 -1 冒充合法 ID。
        """
        if ap_id in self.ap_cache:
            return self.ap_cache[ap_id]

        detail = self.client.networkunit_get(direct_unit_id)
        existing_accesspoints = detail.get("accesspoints") or []
        for accesspoint in existing_accesspoints:
            if endpoints_equal(endpoints, accesspoint.get("endpoints") or {}):
                self.ap_cache[ap_id] = accesspoint["accesspoint_id"]
                return accesspoint["accesspoint_id"]

        if self.dry_run:
            log_to_stderr(f"[dry-run] would append accesspoint for nodeman ap_id={ap_id} onto networkunit={direct_unit_id}")
            return None

        before_ids = {accesspoint["accesspoint_id"] for accesspoint in existing_accesspoints}
        new_accesspoint = {
            "tenant_id": self.tenant_id,
            "bk_networkarea_id": DIRECT_NETWORKAREA_ID,
            # 名称必填（daoAccessPoint.Create 校验非空），按 nodeman 的 ap_id 命名以便溯源
            "accesspoint_name": migrated_access_point_name(ap_id),
            "endpoints": endpoints,
        }
        detail["accesspoints"] = existing_accesspoints + [new_accesspoint]
        self.client.networkunit_update_accesspoints(detail)

        refreshed = self.client.networkunit_get(direct_unit_id)
        for accesspoint in refreshed.get("accesspoints") or []:
            if accesspoint["accesspoint_id"] not in before_ids and endpoints_equal(endpoints, accesspoint.get("endpoints") or {}):
                self.ap_cache[ap_id] = accesspoint["accesspoint_id"]
                return accesspoint["accesspoint_id"]
        raise RuntimeError(f"failed to locate newly created accesspoint for nodeman ap_id={ap_id} after update")

    def check_network_unit_links(
        self,
        bk_networkarea_id: int,
        network_unit: typing.Dict[str, typing.Any],
        direct_unit_id: int,
        accesspoint_id: typing.Optional[int],
    ) -> None:
        """校验已存在管控单元的 links 三个通道都指向本次预期的上游单元与 AccessPoint。

        复用已有单元前必须确认其链路未被人工改动，否则后续 assign 会把主机挂到错误的 AccessPoint 上。
        链路不一致时抛 SkipNetworkUnitError：不修改、不重复创建，只跳过该 Cloud 并记入汇总。
        dry-run 下 accesspoint_id 为 None（本次不会创建），只校验上游 NetworkArea/NetworkUnit。
        """
        links = network_unit.get("links") or {}
        for channel in ("cluster", "file", "data"):
            link = links.get(channel) or {}
            actual = (link.get("bk_networkarea_id"), link.get("bk_networkunit_id"))
            expected = (DIRECT_NETWORKAREA_ID, direct_unit_id)
            if actual != expected:
                raise SkipNetworkUnitError(
                    bk_networkarea_id,
                    f"networkunit={network_unit['bk_networkunit_id']} has links.{channel}={(actual[0], actual[1])}, "
                    f"expected={expected}",
                )
            if accesspoint_id is None:
                continue
            if link.get("accesspoint_id") != accesspoint_id:
                raise SkipNetworkUnitError(
                    bk_networkarea_id,
                    f"networkunit={network_unit['bk_networkunit_id']} has links.{channel}.accesspoint_id="
                    f"{link.get('accesspoint_id')}, expected={accesspoint_id}",
                )

    def ensure_network_unit(
        self, bk_networkarea_id: int, direct_unit_id: int, accesspoint_id: typing.Optional[int]
    ) -> typing.Optional[int]:
        """查找 Cloud 对应管控区域下已有的非直连管控单元，不存在则创建，返回其 bk_networkunit_id。

        bk_networkunit_id 由服务端分配：已存在时取自 networkunit/list，新建时取自
        networkunit/create 响应。已存在但无法安全复用时抛 SkipNetworkUnitError，由调用方跳过该 Cloud。
        dry-run 下不创建，返回 None。
        """
        items = self.client.networkunit_list(bk_networkarea_id, False)
        if len(items) > 1:
            # list 接口不支持排序，无法稳定选中其中一个；多单元并存时既不新建也不猜测，跳过该 Cloud
            unit_ids = [item["bk_networkunit_id"] for item in items]
            raise SkipNetworkUnitError(
                bk_networkarea_id,
                f"multiple non-direct networkunits found: {unit_ids}; cannot decide which one to reuse",
            )

        if items:
            existing_unit_id = items[0]["bk_networkunit_id"]
            self.check_network_unit_links(bk_networkarea_id, items[0], direct_unit_id, accesspoint_id)
            log_to_stderr(f"  reuse existing networkunit={existing_unit_id} for bk_networkarea_id={bk_networkarea_id}")
            return existing_unit_id

        if self.dry_run:
            log_to_stderr(f"[dry-run] would create networkunit for bk_networkarea_id={bk_networkarea_id}")
            return None

        link = {"bk_networkarea_id": DIRECT_NETWORKAREA_ID, "bk_networkunit_id": direct_unit_id, "accesspoint_id": accesspoint_id}
        links = {"cluster": link, "file": link, "data": link}
        return self.client.networkunit_create(bk_networkarea_id, links)

    def assign_hosts(
        self, role: str, bk_host_ids: typing.List[int], target_unit_id: typing.Optional[int]
    ) -> typing.Optional[str]:
        """跳过 blank 角色与已有归属的主机后，批量 assign 剩余主机；role 为 agent 时同步执行，proxy 时返回 workflow_id。"""
        if not bk_host_ids:
            return None

        states = self.client.host_states(bk_host_ids)
        # host/list 只返回当前租户可见的主机。查不到的主机不能当成"未归属"：
        # 服务端 assign 时按 host 反查业务 ID，查不到就得到空的资源集合，
        # IAM 对"资源级 action + 空资源"直接返回 INVALID_ARGUMENT（表现为 3830403 permission denied），
        # 而不是逐台报告"主机不存在"。因此这里先剔除并单独汇总，避免把整批请求打成鉴权失败。
        invisible_ids = [host_id for host_id in bk_host_ids if host_id not in states]
        if invisible_ids:
            log_to_stderr(f"  skip {len(invisible_ids)} {role} host(s) not visible in tenant {self.tenant_id}: {invisible_ids}")
            self.report["skipped_invisible_hosts"].append({"role": role, "bk_host_ids": invisible_ids, "reason": "host not found in tenant"})

        # 业务 ID 为空的主机同样会让服务端的业务资源集合为空，效果与查不到一致，一并剔除
        no_biz_ids = [
            host_id for host_id in bk_host_ids
            if host_id in states and states[host_id].get("biz_id", 0) == 0
        ]
        if no_biz_ids:
            log_to_stderr(f"  skip {len(no_biz_ids)} {role} host(s) without valid biz id: {no_biz_ids}")
            self.report["skipped_invisible_hosts"].append({"role": role, "bk_host_ids": no_biz_ids, "reason": "host has no biz id"})

        excluded_ids = set(invisible_ids) | set(no_biz_ids)
        # node_role=blank 表示主机上既没有 Agent 也没有 Proxy（types.NodeRoleBlank），
        # 这类主机调 agent/proxy assign 都会被服务端以 invalid parameter 拒绝，先复查再跳过。
        blank_ids = [
            host_id for host_id in bk_host_ids
            if host_id not in excluded_ids and states[host_id].get("node_role") == BLANK_NODE_ROLE
        ]
        if blank_ids:
            log_to_stderr(f"  skip {len(blank_ids)} {role} host(s) with blank node role: {blank_ids}")
            self.report["skipped_blank_hosts"].append({"role": role, "bk_host_ids": blank_ids})

        excluded_ids |= set(blank_ids)
        # -1 是服务端对"尚无 HostDynamic 记录"的约定值（见 types.NewBlankNodeDynamic），代表主机未归属任何管控单元
        pending = [
            host_id for host_id in bk_host_ids
            if host_id not in excluded_ids and states[host_id].get("networkunit_id", -1) == -1
        ]
        skipped = [host_id for host_id in bk_host_ids if host_id not in set(pending) | excluded_ids]
        if skipped:
            log_to_stderr(f"  skip {len(skipped)} {role} host(s) already assigned: {skipped}")
        if not pending:
            return None

        if self.dry_run:
            target_desc = f"networkunit={target_unit_id}" if target_unit_id is not None else "networkunit=<to be created>"
            log_to_stderr(f"[dry-run] would assign {len(pending)} {role} host(s) {pending} to {target_desc}")
            return None

        if role == "agent":
            result = self.client.agent_assign_unit_multi(pending, target_unit_id)
            self.report["agent_assign"].append({"bk_networkunit_id": target_unit_id, "bk_host_ids": pending, "result": result})
            if result.get("failed_count"):
                self.report["failures"].append({"stage": "agent_assign", "bk_networkunit_id": target_unit_id, "reasons": result.get("failed_reasons")})
            return None

        result = self.client.proxy_assign_unit_multi(pending, target_unit_id)
        self.report["proxy_assign"].append({"bk_networkunit_id": target_unit_id, "bk_host_ids": pending, "result": result})
        if result.get("failed_count"):
            self.report["failures"].append({"stage": "proxy_assign", "bk_networkunit_id": target_unit_id, "reasons": result.get("failed_reasons")})
        return result.get("workflow_id") or None

    def poll_workflows(self, workflow_ids: typing.List[str], interval_secs: int, timeout_secs: int) -> None:
        """轮询 Proxy assign 产生的全部 workflow，直到变为终止状态或超时。"""
        pending = set(workflow_ids)
        deadline = time.monotonic() + timeout_secs
        statuses: typing.Dict[str, str] = {}
        while pending and time.monotonic() < deadline:
            statuses = self.client.workflow_statuses(list(pending))
            for workflow_id in list(pending):
                status = statuses.get(workflow_id, "")
                if status in TERMINAL_WORKFLOW_STATUSES:
                    log_to_stderr(f"  workflow {workflow_id} finished with status={status}")
                    self.report["workflows"].append({"workflow_id": workflow_id, "status": status})
                    pending.discard(workflow_id)
            if pending:
                time.sleep(interval_secs)
        for workflow_id in pending:
            log_to_stderr(f"  workflow {workflow_id} did not finish within {timeout_secs}s, last status={statuses.get(workflow_id, 'unknown')}")
            self.report["workflows"].append({"workflow_id": workflow_id, "status": "timeout"})
            self.report["failures"].append({"stage": "proxy_workflow_timeout", "workflow_id": workflow_id})

    def run(self, plan: typing.Dict[str, typing.Any], poll_interval_secs: int, poll_timeout_secs: int) -> typing.Dict[str, typing.Any]:
        """按导出计划依次完成 NetworkArea 校验、拓扑创建与 Agent/Proxy assign。"""
        access_points_by_ap_id = {item["ap_id"]: item["endpoints"] for item in plan["access_points"]}
        direct_unit_id = self.find_direct_unit_id()
        log_to_stderr(f"defaultDirectUnit bk_networkunit_id={direct_unit_id}")

        proxy_workflow_ids: typing.List[str] = []
        for network_unit in plan["network_units"]:
            bk_cloud_id = network_unit["bk_cloud_id"]
            # 负数 Cloud ID 在 nodemgr 侧不合法（networkarea/get 直接返回 invalid parameter），跳过而不是算失败
            if bk_cloud_id < 0:
                log_to_stderr(f"  skip bk_cloud_id={bk_cloud_id}: negative cloud id is not migratable")
                continue
            log_to_stderr(f"processing bk_networkarea_id={bk_cloud_id}")
            try:
                self.client.networkarea_get(bk_cloud_id)
            except ApiError as err:
                # networkarea/get 对"记录不存在"也返回 db exec cmd failed（存储层把 mongo 的
                # not found 一并包成 DBExecCmdFailed），因此这里统一按"尚未同步"处理。
                log_to_stderr(f"  NetworkArea not synced, skip this cloud: {err}")
                self.report["failures"].append({"stage": "networkarea_get", "bk_cloud_id": bk_cloud_id, "reason": str(err)})
                continue

            endpoints = access_points_by_ap_id[network_unit["ap_id"]]
            accesspoint_id = self.ensure_access_point(direct_unit_id, network_unit["ap_id"], endpoints)
            try:
                target_unit_id = self.ensure_network_unit(bk_cloud_id, direct_unit_id, accesspoint_id)
            except SkipNetworkUnitError as err:
                # 已有对象不重复创建，也不猜测该复用哪一个；跳过该 Cloud 的 assign，继续处理其他 Cloud
                log_to_stderr(f"  skip bk_cloud_id={bk_cloud_id} networkunit step: {err}")
                self.report["skipped_network_units"].append(
                    {"bk_cloud_id": bk_cloud_id, "accesspoint_id": accesspoint_id, "reason": str(err)}
                )
                continue
            self.report["network_units"].append(
                {
                    "bk_cloud_id": bk_cloud_id,
                    # dry-run 未实际创建时二者为 null，表示真实执行时才由服务端分配
                    "bk_networkunit_id": target_unit_id,
                    "accesspoint_id": accesspoint_id,
                }
            )

            self.assign_hosts("agent", network_unit["agent_host_ids"], target_unit_id)
            workflow_id = self.assign_hosts("proxy", network_unit["proxy_host_ids"], target_unit_id)
            if workflow_id:
                proxy_workflow_ids.append(workflow_id)

        direct_agent_host_ids = plan["direct_unit"]["agent_host_ids"]
        log_to_stderr(f"processing bk_networkarea_id={DIRECT_NETWORKAREA_ID} (direct), {len(direct_agent_host_ids)} agent host(s) to assign")
        self.assign_hosts("agent", direct_agent_host_ids, direct_unit_id)

        if proxy_workflow_ids and not self.dry_run:
            log_to_stderr(f"polling {len(proxy_workflow_ids)} proxy assign workflow(s)")
            self.poll_workflows(proxy_workflow_ids, poll_interval_secs, poll_timeout_secs)

        return self.report


def parse_args() -> argparse.Namespace:
    """解析命令行参数。"""
    parser = argparse.ArgumentParser(description="读取 export_nodeman_topo.py 产出的 JSON，经 API 网关调用 nodemgr 接口完成拓扑迁移")
    parser.add_argument("--input", required=True, help="导出 JSON 文件路径")
    parser.add_argument("--tenant-id", required=True, help="目标租户 ID")
    parser.add_argument(
        "--apigw-base", required=True,
        help="网关中 nodemgr 的环境地址，如 https://bkapi.example.com/api/nodemgr/prod；请求路径 /api/v3/... 拼接在其后",
    )
    parser.add_argument("--app-code", required=True, help="有 nodemgr 网关资源权限的应用 ID")
    parser.add_argument("--app-secret", required=True, help="上述应用的 secret")
    parser.add_argument("--username", required=True, help="写入请求上下文的 bk_username，用于租户负责人与 IAM 校验")
    parser.add_argument("--poll-interval", type=int, default=DEFAULT_POLL_INTERVAL_SECS, help="轮询 Proxy assign workflow 的间隔秒数")
    parser.add_argument("--poll-timeout", type=int, default=DEFAULT_POLL_TIMEOUT_SECS, help="轮询 Proxy assign workflow 的超时秒数")
    parser.add_argument("--dry-run", action="store_true", help="只执行只读查询并打印将要执行的动作，不实际写入")
    parser.add_argument("--debug", action="store_true", help="打印每次请求的 URL、租户、请求体与响应体，用于排查租户/参数问题")
    return parser.parse_args()


def main() -> None:
    """脚本入口：校验参数、加载导出数据、执行迁移并打印汇总报告。"""
    args = parse_args()
    if not TENANT_ID_PATTERN.match(args.tenant_id):
        raise SystemExit(f"invalid --tenant-id: {args.tenant_id}")

    with open(args.input, "r", encoding="utf-8") as handle:
        plan = json.load(handle)

    client = ApiClient(
        args.apigw_base, args.app_code, args.app_secret, args.username, args.tenant_id, debug=args.debug
    )
    migrator = Migrator(client, args.tenant_id, args.dry_run)
    report = migrator.run(plan, args.poll_interval, args.poll_timeout)

    log_to_stderr("---- summary ----")
    log_to_stderr(json.dumps(report, indent=2, ensure_ascii=False))
    if report["failures"]:
        raise SystemExit(f"migration finished with {len(report['failures'])} failure(s)")


if __name__ == "__main__":
    main()
