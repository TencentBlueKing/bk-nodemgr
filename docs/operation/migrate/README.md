# 数据迁移

存放 bk-nodemgr 相关的跨系统数据迁移手册。每个迁移场景一个子目录，包含操作手册和所需脚本。

## [nodeman 插件进程迁移](nodeman_process_to_nodemgr/README.md)

蓝鲸 7.2 升级至 7.3 时，将 nodeman 安装的主插件进程与主配置导出为 mongosh 导入文件，回填到 nodemgr 的 processV2 集合，并触发状态同步。

## [nodeman 权限迁移映射表（CSV）](nodeman_permission_to_nodemgr/permission_mapping.csv)

定义旧版 nodeman 的 action、resource 到 nodemgr 的 action、resource 和 role ID 的映射关系及授权范围。权限转换由 IAM V3 → IAM V4 的权限迁移逻辑完成；该表是迁移规则说明，不是需要在 nodemgr 中单独执行的导入文件。

映射以 `biz`、`networkarea` 为核心授权粒度，允许按目标角色扩大权限；本次成功迁入任一角色的主体统一获得 `package_manager` 对全部 `package_type`、`package` 的授权。各 action 的具体角色、资源范围及异常处理规则见表格。
