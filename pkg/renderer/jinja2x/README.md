# jinja2x

## 设计意图

本包为 bk-nodemgr 项目提供 Jinja2 模板渲染能力，解决 Go 程序中需要复杂模板语法（特别是配置文件生成场景）的问题。

## 功能

- **模板字符串渲染**：`Render` / `Handler.Render` 按标准 Jinja2 语法渲染模板字符串。
- **上下文循环展开（二次渲染）**：`Handler.RenderNestedMapWithContext`（见 `nested.go`）把渲染上下文（字典数据）里的 `$for`/`$item`/`$body` 结构逐项展开成列表：`$for` 指向上下文中的数组路径，`$item` 是绑定到每个元素的变量名，`$body` 是逐项渲染的模板体，三者齐全才展开。`pkg/renderer.RenderNestedMapWithContext` 经由此方法完成上下文展开。
- **内嵌渲染进程管理**：按需启动并复用内嵌 Jinja2 HTTP Server。

## 运行方式

每个 Go 进程按需启动一个内嵌 Jinja2 HTTP Server，通过 `127.0.0.1` 通信并复用连接。Server 退出后，下一次渲染自动启动新的 Server。当次失败的请求不会自动重试。

默认端口范围为 `28150–28159`，Backend 可通过 `jinja2x.portRange` 配置。进程间请求携带随机认证令牌，端口不需要对外开放。

## API 使用

### 基本渲染

```go
// 包级别函数
result, err := jinja2x.Render("Hello {{ name }}!", map[string]any{"name": "World"})

// 或使用 Handler
handler := jinja2x.New()
result, err := handler.Render("Server: {{ host }}:{{ port }}", map[string]any{
    "host": "localhost",
    "port": 8080,
})
```
