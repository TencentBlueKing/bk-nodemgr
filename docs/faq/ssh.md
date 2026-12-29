# SSH 连接 FAQ

## 低版本操作系统主机安装或探测失败，提示 `ssh: no common algorithm`，怎么办？

请联系主机管理员，优先升级**目标主机上的 SSH 服务端**。只升级本机的 SSH 客户端不会改变目标主机提供的算法。

例如，安装 Windows 节点时，任务提示“步骤执行失败，即将重试”，错误详情中包含以下内容（节选）：

```text
ssh: handshake failed: ssh: no common algorithm for key exchange;
we offered: ["mlkem768x25519-sha256" "curve25519-sha256" ...],
peer offered: ["diffie-hellman-group1-sha1"]
```

这表示目标主机只提供了 `diffie-hellman-group1-sha1`，而节点管理不支持用它建立连接。双方在密钥交换阶段就已失败，还没有验证账号和密码。反复重试或修改密码都不能解决这个问题。

请将完整报错交给主机管理员，按 `no common algorithm for` 后的算法类别检查服务端配置。本例中，目标主机至少要启用一种节点管理也提供的安全密钥交换算法，例如 `curve25519-sha256`。如果当前版本不支持，请升级到支持相应算法且仍有安全维护的版本，再回到节点管理重试原任务。

如果日志只提示连接超时、连接被拒绝或认证失败，请先检查网络、端口或登录凭据。
