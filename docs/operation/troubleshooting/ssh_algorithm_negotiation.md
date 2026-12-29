# 多台低版本操作系统主机 SSH 算法协商失败

## 现象

如果多台主机在探测或安装时提示 `ssh: no common algorithm for ...`，先查看 `last-err` 中的具体原因。以下是安装 Windows 节点时的报错示例（节选并换行）：

```text
failed to create windows ssh client: failed to connect to windows ssh host:
fn all failed, max-retries(5), last-err(ssh: handshake failed:
ssh: no common algorithm for key exchange;
we offered: ["mlkem768x25519-sha256" "curve25519-sha256" "curve25519-sha256@libssh.org"
             "ecdh-sha2-nistp256" "ecdh-sha2-nistp384" "ecdh-sha2-nistp521"
             "diffie-hellman-group14-sha256" "diffie-hellman-group14-sha1"
             "ext-info-c" "kex-strict-c-v00@openssh.com"],
peer offered: ["diffie-hellman-group1-sha1"]
```

本例中，`key exchange` 表示失败的是密钥交换。目标主机（`peer offered`）只提供了 `diffie-hellman-group1-sha1`，节点管理（`we offered`）列表中的 `diffie-hellman-group14-sha1` 与它不是同一算法。双方没有共同的密钥交换算法，增加重试次数或更换登录凭据都无法解决。

如果只有少量主机受影响，参见 [SSH 连接 FAQ](../../faq/ssh.md)。

## 原因与确认方法

节点管理与目标主机需要在密钥交换、主机密钥、加密和消息认证码等类别中协商出双方都支持的算法。目标主机的 SSH 服务版本过旧，或服务配置限制了可用算法，都可能导致协商失败。

1. 按报错中的算法类别、目标主机的 SSH 服务版本和配置分组，统计每组受影响的主机数量及业务范围。不要把超时和认证失败计入其中。
2. 每组选一台主机，对比日志中的 `we offered` 和 `peer offered`。需要确认 OpenSSH 客户端支持的算法时，可在节点管理服务所在环境使用 `ssh -Q <类别>` 查看，例如 `ssh -Q cipher`、`ssh -Q kex`、`ssh -Q mac`、`ssh -Q key`。这些命令只列出本机客户端编译支持的算法，不代表目标主机实际提供的算法；目标主机的可用列表仍应以 `peer offered` 和服务配置为准。请主机管理员确认服务端是缺少相应安全算法，还是支持但未启用。
3. 在样本主机上修正服务配置，必要时升级 SSH 服务端。通过原来的 Backend 或 Relay 路径重试同一任务，确认探测或安装恢复后再分批推广。

## 部署方如何评估兼容性需求

优先分批升级目标主机。若大量主机在业务窗口内无法升级，由部署方会同安全负责人评估是否接受环境级的安全例外，不能仅凭主机数量决定。

- **影响范围**：在整个环境中开放全部 SSH 算法会将存在已知安全问题的算法也纳入协商范围，影响可能超出报错的目标主机。评估时应覆盖同一环境中其他业务的连接和所用账号权限。
- **业务影响**：明确哪些任务必须在升级前完成，哪些可以延后。对暂时无法升级的主机单独安排维护窗口或迁移计划。
- **退出条件**：明确负责团队、升级期限和复测标准。各组主机应能使用安全算法完成 SSH 握手，并成功执行原任务。

经评估接受风险后，可在 Backend 和 Relay 的部署配置中将 `sshx.allowInsecureAlgorithms` 设为 `true` 并重启服务，同时启用安全与全部 SSH 算法；恢复仅安全算法时将该值设回 `false` 并重启。
