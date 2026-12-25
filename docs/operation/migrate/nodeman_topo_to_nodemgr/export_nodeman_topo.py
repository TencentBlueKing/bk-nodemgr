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
import sys
import typing
from datetime import datetime, timezone
from pathlib import Path

try:
    from django.core.management.base import BaseCommand
except ImportError:  # 独立运行（--mysql-host 直连模式）时不需要 Django 环境
    BaseCommand = None  # type: ignore[assignment,misc]

DEFAULT_OUTPUT_PATH = "nodeman_topo_export.json"

NODE_TYPE_AGENT = "AGENT"
NODE_TYPE_PAGENT = "PAGENT"
NODE_TYPE_PROXY = "PROXY"
DIRECT_CLOUD_ID = 0

# port_config 字段到 nodemgr AccessPoint 三个下游通道的映射，详见 design.md 第 4.2/6 节交叉验证。
PORT_CONFIG_CHANNELS = {
    "taskserver": ("cluster", "io_port"),
    "btfileserver": ("file", "file_topology_bind_port"),
    "dataserver": ("data", "data_port"),
}

# nodeman Django 模型的默认表名（app_label + model_name 小写），直连 MySQL 模式按此读取。
CLOUD_TABLE = "node_man_cloud"
HOST_TABLE = "node_man_host"
ACCESS_POINT_TABLE = "node_man_accesspoint"
INSTALL_CHANNEL_TABLE = "node_man_installchannel"

DEFAULT_MYSQL_HOST = "127.0.0.1"
DEFAULT_MYSQL_PORT = 3306
DEFAULT_MYSQL_CHARSET = "utf8mb4"


def log_to_stderr(message: str) -> None:
    """输出迁移日志到 stderr。"""
    print(message, file=sys.stderr)


def json_column(value: typing.Any, default: typing.Any) -> typing.Any:
    """解析数据库中的 JSON 字段，空值返回调用方指定的默认值。"""
    if value is None or value == "":
        return default
    if isinstance(value, (list, dict)):
        return value
    if isinstance(value, bytes):
        value = value.decode("utf-8")
    return json.loads(value)


def get_now_iso() -> str:
    """生成带毫秒精度的 UTC ISO 时间字符串。"""
    return datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.%f")[:-3] + "Z"


def connect_mysql(config: typing.Dict[str, typing.Any]) -> typing.Any:
    """建立 MySQL 连接，优先 pymysql，回退 mysqlclient(MySQLdb)，都不可用时报错退出。"""
    # config 可能已带 charset（--mysql-charset），用副本 + setdefault 补默认值，避免重复传参。
    kwargs = dict(config)
    kwargs.setdefault("charset", DEFAULT_MYSQL_CHARSET)

    try:
        import pymysql

        return pymysql.connect(cursorclass=pymysql.cursors.DictCursor, **kwargs)
    except ImportError:
        pass

    try:
        import MySQLdb
        import MySQLdb.cursors

        return MySQLdb.connect(cursorclass=MySQLdb.cursors.DictCursor, **kwargs)
    except ImportError as error:
        raise RuntimeError(
            "直连模式需要 MySQL 客户端库，请先安装：pip install pymysql（或改用 Pod 内 Django 命令模式）"
        ) from error


class DjangoSource(object):
    """通过 nodeman Django ORM 读取源数据，需在 nodeman 代码库环境（Pod 内）使用。"""

    def __init__(self) -> None:
        """延迟导入 Django 模型，避免独立运行模式下的导入失败。"""
        from apps.node_man.models import AccessPoint, Cloud, Host, InstallChannel

        self.cloud_model = Cloud
        self.host_model = Host
        self.access_point_model = AccessPoint
        self.install_channel_model = InstallChannel

    def fetch_clouds(self) -> typing.Dict[int, typing.Dict[str, typing.Any]]:
        """读取全部 Cloud 记录并按 bk_cloud_id 建立索引。"""
        clouds = {}
        records = self.cloud_model.objects.values("bk_cloud_id", "ap_id", "is_visible", "is_deleted")
        for record in records:
            clouds[record["bk_cloud_id"]] = record
        return clouds

    def fetch_install_channel_cloud_ids(self) -> typing.Set[int]:
        """读取存在安装通道的 Cloud ID 集合，命中的 Cloud 整体不处理。"""
        return {
            record["bk_cloud_id"]
            for record in self.install_channel_model.objects.values("bk_cloud_id")
            if record["bk_cloud_id"] is not None
        }

    def fetch_hosts(self) -> typing.List[typing.Dict[str, typing.Any]]:
        """读取全部 Host 记录。"""
        return list(
            self.host_model.objects.values(
                "bk_host_id", "bk_cloud_id", "node_type", "ap_id", "install_channel_id"
            )
        )

    def fetch_access_points(self, ap_ids: typing.Iterable[int]) -> typing.Dict[int, typing.Dict[str, typing.Any]]:
        """按 ID 批量读取 AccessPoint 记录。"""
        ap_ids = sorted(set(ap_ids))
        if not ap_ids:
            return {}
        records = self.access_point_model.objects.filter(id__in=ap_ids).values(
            "id", "taskserver", "btfileserver", "dataserver", "port_config"
        )
        return {record["id"]: record for record in records}


class MysqlSource(object):
    """通过 MySQL 直连读取 nodeman 源表，可在任意能访问该库的环境运行（只读 SELECT）。"""

    def __init__(self, config: typing.Dict[str, typing.Any]) -> None:
        """建立 MySQL 连接，连接失败直接抛出，不做重试。"""
        self.connection = connect_mysql(config)

    def query(self, sql: str, params: typing.Tuple = ()) -> typing.List[typing.Dict[str, typing.Any]]:
        """执行只读查询并返回字典列表。"""
        with self.connection.cursor() as cursor:
            cursor.execute(sql, params)
            return list(cursor.fetchall())

    def fetch_clouds(self) -> typing.Dict[int, typing.Dict[str, typing.Any]]:
        """读取全部 Cloud 记录并按 bk_cloud_id 建立索引。"""
        records = self.query(
            f"SELECT bk_cloud_id, ap_id, is_visible, is_deleted FROM {CLOUD_TABLE}"
        )
        return {record["bk_cloud_id"]: record for record in records}

    def fetch_install_channel_cloud_ids(self) -> typing.Set[int]:
        """读取存在安装通道的 Cloud ID 集合，命中的 Cloud 整体不处理。"""
        records = self.query(
            f"SELECT DISTINCT bk_cloud_id FROM {INSTALL_CHANNEL_TABLE} WHERE bk_cloud_id IS NOT NULL"
        )
        return {record["bk_cloud_id"] for record in records}

    def fetch_hosts(self) -> typing.List[typing.Dict[str, typing.Any]]:
        """读取全部 Host 记录。"""
        return self.query(
            f"SELECT bk_host_id, bk_cloud_id, node_type, ap_id, install_channel_id FROM {HOST_TABLE}"
        )

    def fetch_access_points(self, ap_ids: typing.Iterable[int]) -> typing.Dict[int, typing.Dict[str, typing.Any]]:
        """按 ID 批量读取 AccessPoint 记录。"""
        ap_ids = sorted(set(ap_ids))
        if not ap_ids:
            return {}
        placeholders = ", ".join(["%s"] * len(ap_ids))
        records = self.query(
            "SELECT id, taskserver, btfileserver, dataserver, port_config "
            f"FROM {ACCESS_POINT_TABLE} WHERE id IN ({placeholders})",
            tuple(ap_ids),
        )
        return {record["id"]: record for record in records}


class ExportHandler(object):
    """nodeman 拓扑数据（Cloud/Host/AccessPoint/InstallChannel）导出处理器。"""

    def __init__(self, source: typing.Union[DjangoSource, MysqlSource]) -> None:
        """初始化数据源、导出时间戳与各类跳过/排除记录容器。"""
        self.source = source
        self.now_iso = get_now_iso()
        self.skipped: typing.Dict[str, typing.List[int]] = {
            "install_channel_hosts": [],
            "cloud0_special_role_hosts": [],
            "install_channel_clouds": [],
            "ap_mismatch_hosts": [],
            "unmapped_role_hosts": [],
            "missing_accesspoint_clouds": [],
            "invalid_cloud_ids": [],
            "orphan_cloud_hosts": [],
        }
        self.excluded_clouds: typing.List[int] = []

    @staticmethod
    def build_endpoints(
        ap_record: typing.Dict[str, typing.Any],
    ) -> typing.Optional[typing.Dict[str, typing.List[str]]]:
        """按 port_config 把 taskserver/btfileserver/dataserver 转换为 nodemgr 的三通道 host:port 列表。"""
        port_config = json_column(ap_record["port_config"], {})
        endpoints = {}
        for source_field, (channel, port_field) in PORT_CONFIG_CHANNELS.items():
            port = port_config.get(port_field)
            if port is None:
                return None
            servers = json_column(ap_record[source_field], [])
            # GSE requires unbracketed IPv6:port for all three access channels.
            endpoints[channel] = [
                f"{server['outer_ip']}:{port}" for server in servers if server.get("outer_ip")
            ]
        return endpoints

    def classify_cloud(self, cloud: typing.Dict[str, typing.Any]) -> str:
        """判断一个 Cloud 属于排除 / 跳过 / 可迁移中的哪一类。"""
        if cloud["is_deleted"] or not cloud["is_visible"]:
            return "excluded"
        return "eligible"

    def build_plan(self) -> typing.Dict[str, typing.Any]:
        """执行全部分组、过滤与去重规则，组装导出计划。"""
        clouds = self.source.fetch_clouds()
        install_channel_cloud_ids = self.source.fetch_install_channel_cloud_ids()
        hosts = self.source.fetch_hosts()

        eligible_cloud_ids = set()
        for bk_cloud_id, cloud in clouds.items():
            # nodemgr 的 bk_networkarea_id 不接受负数（Validate 直接拒绝），这类 Cloud 不参与迁移
            if bk_cloud_id < 0:
                self.skipped["invalid_cloud_ids"].append(bk_cloud_id)
                continue
            if self.classify_cloud(cloud) == "excluded":
                self.excluded_clouds.append(bk_cloud_id)
                continue
            if bk_cloud_id in install_channel_cloud_ids:
                self.skipped["install_channel_clouds"].append(bk_cloud_id)
                continue
            eligible_cloud_ids.add(bk_cloud_id)

        # nodeman 不为 bk_cloud_id=0 保存 node_man_cloud 记录，它把直连区域视为天然存在，
        # 因此 Cloud-0 无法通过 Cloud 行判断可迁移性：只要没进 installchannel 表就一律视为可迁移。
        if DIRECT_CLOUD_ID in install_channel_cloud_ids:
            self.skipped["install_channel_clouds"].append(DIRECT_CLOUD_ID)
        else:
            eligible_cloud_ids.add(DIRECT_CLOUD_ID)

        direct_unit_agent_host_ids: typing.List[int] = []
        network_units: typing.Dict[int, typing.Dict[str, typing.Any]] = {
            bk_cloud_id: {"ap_id": clouds[bk_cloud_id]["ap_id"], "proxy_host_ids": [], "agent_host_ids": []}
            for bk_cloud_id in eligible_cloud_ids
            if bk_cloud_id != DIRECT_CLOUD_ID
        }

        for host in hosts:
            bk_host_id = host["bk_host_id"]
            bk_cloud_id = host["bk_cloud_id"]
            if bk_cloud_id not in eligible_cloud_ids:
                # Cloud 行不存在属数据异常（非直连 Cloud 本应都有记录），单独记录避免 Host 连同 Cloud 一起消失
                if bk_cloud_id not in clouds:
                    self.skipped["orphan_cloud_hosts"].append(bk_host_id)
                continue  # 所属 Cloud 已被排除或整体跳过，不单独记录该 Host

            if host["install_channel_id"] is not None:
                self.skipped["install_channel_hosts"].append(bk_host_id)
                continue

            node_type = host["node_type"]
            if bk_cloud_id == DIRECT_CLOUD_ID and node_type in (NODE_TYPE_PAGENT, NODE_TYPE_PROXY):
                self.skipped["cloud0_special_role_hosts"].append(bk_host_id)
                continue

            # Cloud-0 没有 Cloud 行，且其 ap_id 本就不迁移（design 4.1.3.1），不做比较
            if bk_cloud_id != DIRECT_CLOUD_ID and host["ap_id"] != clouds[bk_cloud_id]["ap_id"]:
                self.skipped["ap_mismatch_hosts"].append(bk_host_id)
                continue

            if bk_cloud_id == DIRECT_CLOUD_ID:
                if node_type == NODE_TYPE_AGENT:
                    direct_unit_agent_host_ids.append(bk_host_id)
                else:
                    self.skipped["unmapped_role_hosts"].append(bk_host_id)
            elif node_type == NODE_TYPE_PROXY:
                network_units[bk_cloud_id]["proxy_host_ids"].append(bk_host_id)
            elif node_type == NODE_TYPE_PAGENT:
                network_units[bk_cloud_id]["agent_host_ids"].append(bk_host_id)
            else:
                self.skipped["unmapped_role_hosts"].append(bk_host_id)

        ap_records = self.source.fetch_access_points(unit["ap_id"] for unit in network_units.values())
        access_points: typing.Dict[int, typing.Dict[str, typing.List[str]]] = {}
        for bk_cloud_id in sorted(network_units):
            ap_id = network_units[bk_cloud_id]["ap_id"]
            ap_record = ap_records.get(ap_id)
            endpoints = self.build_endpoints(ap_record) if ap_record else None
            if endpoints is None:
                self.skipped["missing_accesspoint_clouds"].append(bk_cloud_id)
                del network_units[bk_cloud_id]
                continue
            access_points.setdefault(ap_id, endpoints)

        return {
            "generated_at": self.now_iso,
            "access_points": [
                {"ap_id": ap_id, "endpoints": endpoints} for ap_id, endpoints in sorted(access_points.items())
            ],
            "network_units": [
                {"bk_cloud_id": bk_cloud_id, **network_units[bk_cloud_id]}
                for bk_cloud_id in sorted(network_units)
            ],
            "direct_unit": {"agent_host_ids": sorted(direct_unit_agent_host_ids)},
            "skipped": {key: sorted(values) for key, values in self.skipped.items()},
            "excluded_clouds": sorted(self.excluded_clouds),
        }

    def print_summary(self, plan: typing.Dict[str, typing.Any]) -> None:
        """输出导出计划摘要，供操作者先行判断迁移范围。"""
        log_to_stderr(
            f"access_points: {len(plan['access_points'])}, network_units: {len(plan['network_units'])}, "
            f"direct_unit.agent_host_ids: {len(plan['direct_unit']['agent_host_ids'])}"
        )
        for network_unit in plan["network_units"]:
            log_to_stderr(
                f"  bk_cloud_id={network_unit['bk_cloud_id']} ap_id={network_unit['ap_id']} "
                f"proxy_host_ids={len(network_unit['proxy_host_ids'])} "
                f"agent_host_ids={len(network_unit['agent_host_ids'])}"
            )
        for key, values in plan["skipped"].items():
            if values:
                log_to_stderr(f"  skipped.{key}: {len(values)}")
        if plan["excluded_clouds"]:
            log_to_stderr(f"  excluded_clouds: {plan['excluded_clouds']}")

    def export(self, output_path: str) -> None:
        """执行完整导出流程并写出 JSON 文件。"""
        plan = self.build_plan()
        self.print_summary(plan)

        path = Path(output_path)
        path.write_text(json.dumps(plan, indent=2, ensure_ascii=False), encoding="utf-8")
        log_to_stderr(f"wrote export file: {path}")


def parse_args(argv: typing.List[str]) -> argparse.Namespace:
    """解析独立运行（直连 MySQL）模式的命令行参数。"""
    parser = argparse.ArgumentParser(
        description="导出 nodeman 拓扑数据（直连 MySQL 模式；Pod 内可用 manage.py 方式运行）",
    )
    parser.add_argument("--output", default=DEFAULT_OUTPUT_PATH, help="导出 JSON 文件路径")
    parser.add_argument("--mysql-host", default=DEFAULT_MYSQL_HOST, help="MySQL 地址")
    parser.add_argument("--mysql-port", type=int, default=DEFAULT_MYSQL_PORT, help="MySQL 端口")
    parser.add_argument("--mysql-user", required=True, help="MySQL 用户名（建议使用只读账号）")
    parser.add_argument("--mysql-password", default="", help="MySQL 密码")
    parser.add_argument("--mysql-db", required=True, help="nodeman 所在的 MySQL 库名")
    parser.add_argument("--mysql-charset", default=DEFAULT_MYSQL_CHARSET, help="连接字符集")
    return parser.parse_args(argv)


def main(argv: typing.List[str]) -> int:
    """独立运行入口：直连 MySQL 读取并导出。"""
    args = parse_args(argv)
    config = {
        "host": args.mysql_host,
        "port": args.mysql_port,
        "user": args.mysql_user,
        "password": args.mysql_password,
        "database": args.mysql_db,
        "charset": args.mysql_charset,
    }
    ExportHandler(MysqlSource(config)).export(args.output)
    return 0


if BaseCommand is not None:

    class Command(BaseCommand):
        help = "导出 nodeman 拓扑数据（Cloud/Host/AccessPoint/InstallChannel）供迁移至 nodemgr"

        def add_arguments(self, parser) -> None:
            """声明导出文件路径参数。"""
            parser.add_argument("--output", default=DEFAULT_OUTPUT_PATH, help="导出 JSON 文件路径")

        def handle(self, *args, **options):
            """Django 管理命令入口，执行拓扑数据导出。"""
            ExportHandler(DjangoSource()).export(options["output"])


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
