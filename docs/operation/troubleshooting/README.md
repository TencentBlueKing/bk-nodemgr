# 疑难问题排查

记录 bk-nodemgr 运行过程中不易从表面错误判断根因的故障案例。每个案例包含现象、根因、确认方法和处理原则。

## [Redis Cluster 跨环境消费 Machinery 任务](redis_cluster_machinery_queue_isolation.md)

两套 bk-nodemgr 环境共用 Redis Cluster 时，因 `redis.db` 无法隔离且 Machinery 队列同名，导致任务被另一套环境消费并报 `oper_inst_data not found`。

## [多台低版本操作系统主机 SSH 算法协商失败](ssh_algorithm_negotiation.md)

多台低版本操作系统主机提示 `ssh: no common algorithm` 时，如何确认影响范围、分批升级 SSH 服务并评估环境级兼容风险。

## [虚拟用户变更后解析结果未立即更新](virtual_user_cache.md)

多租户虚拟用户的成功解析结果在进程内缓存 1 分钟，用户管理侧变更后可能短暂使用旧值。说明缓存适用范围、多副本结果不一致的原因和排查方法。
