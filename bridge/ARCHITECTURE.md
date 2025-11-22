# ROMA MCP Bridge 架构说明

## 正确的架构 ✅

```
┌─────────────────────────────────────────────────────────────┐
│  Claude Desktop (用户的笔记本/工作站)                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  配置: ~/.config/Claude/claude_desktop_config.json   │   │
│  │  {                                                   │   │
│  │    "mcpServers": {                                   │   │
│  │      "roma": {                                       │   │
│  │        "command": "roma-mcp-bridge",                 │   │
│  │        "env": {                                      │   │
│  │          "ROMA_SSH_HOST": "10.2.2.230",             │   │
│  │          "ROMA_SSH_PORT": "2200",                   │   │
│  │          "ROMA_SSH_USER": "super",                  │   │
│  │          "ROMA_SSH_KEY": "$(cat ~/.ssh/roma_key)"   │   │
│  │        }                                            │   │
│  │      }                                              │   │
│  │    }                                                │   │
│  │  }                                                  │   │
│  └──────────────────────────────────────────────────────┘   │
│         ↓ 启动子进程                                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  roma-mcp-bridge (轻量级，~8MB)                      │   │
│  │  - 监听 stdin (接收 Claude 的 JSON-RPC)             │   │
│  │  - 写入 stdout (返回结果)                            │   │
│  └──────────────────────────────────────────────────────┘   │
└───────────────────────┬─────────────────────────────────────┘
                        │ stdio (JSON-RPC 2.0)
                        ↓
┌────────────────────────────────────────────────────────────┐
│  MCP Bridge 进程 (本地运行)                                 │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  协议转换：JSON-RPC ↔ SSH 命令                       │  │
│  │                                                       │  │
│  │  MCP 工具调用:                                        │  │
│  │  {                                                   │  │
│  │    "tool": "execute_command",                        │  │
│  │    "arguments": {                                    │  │
│  │      "identifier": "server1",                        │  │
│  │      "command": "df -h"                              │  │
│  │    }                                                 │  │
│  │  }                                                   │  │
│  │         ↓ 转换                                        │  │
│  │  SSH 命令:                                            │  │
│  │  ln linux server1 "df -h"                            │  │
│  └──────────────────────────────────────────────────────┘  │
└───────────────────────┬────────────────────────────────────┘
                        │ SSH 连接 (tcp:2200)
                        ↓
┌────────────────────────────────────────────────────────────┐
│  ROMA 跳板机服务器 (10.2.2.230:2200)                       │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  ROMA SSH Server                                      │  │
│  │  - 接收 SSH 连接和命令                                │  │
│  │  - 解析命令: ln linux server1 "df -h"                │  │
│  └──────────────────────────────────────────────────────┘  │
│         ↓                                                   │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  ROMA 核心逻辑 (SessionHandler → TUI → cmds)          │  │
│  │  ✅ 用户认证 (SSH Key)                               │  │
│  │  ✅ 权限检查 (角色: super/ops/trial/ordinary)         │  │
│  │  ✅ 查询数据库 (获取 server1 的 IP/凭证)              │  │
│  │  ✅ 审计日志 (记录操作)                               │  │
│  └──────────────────────────────────────────────────────┘  │
│         ↓                                                   │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  SSH 客户端 (sshd.NewSSHClient)                       │  │
│  │  - 连接到目标服务器 (server1)                         │  │
│  └──────────────────────────────────────────────────────┘  │
└───────────────────────┬────────────────────────────────────┘
                        │ SSH 连接 (tcp:22)
                        ↓
┌────────────────────────────────────────────────────────────┐
│  目标服务器 (server1: 192.168.1.100)                       │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  执行命令: df -h                                      │  │
│  │  返回输出:                                            │  │
│  │  Filesystem  Size Used Avail Use% Mounted on         │  │
│  │  /dev/sda1   100G  45G   50G  47% /                  │  │
│  └──────────────────────────────────────────────────────┘  │
└────────────────────────────────────────────────────────────┘
```

## 为什么这样设计？

### 1. MCP Bridge 为什么要 SSH 到 ROMA？

**因为 ROMA 本身就是跳板机！**

```bash
# 用户正常使用 ROMA
ssh super@10.2.2.230 -p 2200 -i ~/.ssh/id_rsa
> ls linux                        # 列出 Linux 资源
> ln linux server1 "df -h"        # 在 server1 上执行命令

# MCP Bridge 做同样的事（非交互式）
ssh super@10.2.2.230 -p 2200 "ls linux"
ssh super@10.2.2.230 -p 2200 "ln linux server1 'df -h'"
```

**优势**：
- ✅ 完全复用 ROMA 的认证、权限、审计系统
- ✅ 不需要直接访问 ROMA 数据库
- ✅ 不需要管理目标服务器的凭证
- ✅ 所有操作都经过 ROMA 的统一管理

### 2. 为什么不通过 HTTP API？

```
❌ 方案 A：HTTP API
MCP Bridge → HTTP POST /api/v1/ssh/execute → ROMA HTTP Server → SSH → 目标

问题：
1. 需要 ROMA HTTP Server 运行 (额外的服务)
2. 多一层 HTTP 开销 (延迟更高)
3. 需要维护 API Key 认证系统
4. HTTP Server 需要额外的维护和监控

✅ 方案 B：SSH 到 ROMA（当前方案）
MCP Bridge → SSH → ROMA SSH Server → SSH → 目标

优势：
1. ROMA SSH Server 已经在运行 (跳板机核心功能)
2. 直接连接，延迟更低
3. 使用 SSH Key 认证 (更安全)
4. 无需额外维护
```

### 3. 为什么不直接访问数据库和 SSH？

```
❌ 方案 C：直接访问
MCP Bridge → ROMA DB → 获取资源信息 → 直接 SSH 到目标

问题：
1. 需要暴露 ROMA 数据库给 MCP Bridge
2. 需要在 MCP Bridge 中重新实现权限检查
3. 需要在 MCP Bridge 中重新实现审计日志
4. 绕过了 ROMA 的统一管理
5. MCP Bridge 变成了一个"完整服务"（不再轻量）

✅ 当前方案
MCP Bridge → SSH → ROMA (权限+审计+凭证管理)

优势：
1. MCP Bridge 保持轻量级 (~500 行代码)
2. 所有业务逻辑都在 ROMA 中
3. 统一的权限和审计
4. 不需要直接访问数据库
```

## ROMA 的非交互式命令支持

ROMA 的 `SessionHandler` 实现了智能命令处理：

```go
// core/services/handler.go
func SessionHandler(sess *ssh.Session) {
    rawCmd := (*sess).RawCommand()  // 获取命令
    
    if rawCmd != "" {
        // 有命令：非交互式模式
        // 执行命令并输出结果，然后退出
        jps.Run(remainingCmd, remainingArgs, sess)
    } else {
        // 无命令：交互式模式
        // 进入 TUI 交互式 shell
    }
}

// core/tui/tui.go
func (ui *TUI) ShowMenu(remainingCmd string, remainingArgs []string) {
    if remainingCmd != "" {
        // 直接执行命令并退出
        line := strings.Join(append([]string{remainingCmd}, remainingArgs...), " ")
        output, _, err := ui.executeCommand(l, line, page, history)
        ui.echo_e(output)
        return  // ⭐ 关键：执行后直接退出
    }
    
    // 否则进入交互式循环
    for {
        line, _ := l.Readline()
        // ...
    }
}
```

**示例**：

```bash
# 非交互式：执行命令并立即退出
$ ssh super@roma "ls linux"
test-linux-web-001 test-linux-db-001 test-linux-app-001

# 非交互式：在 server1 上执行命令并立即退出
$ ssh super@roma "ln linux test-linux-web-001 'uptime'"
10:30:15 up 5 days,  2:15,  3 users,  load average: 0.15, 0.18, 0.12

# 交互式：不带命令，进入 shell
$ ssh super@roma
super.roma ~ ls linux
test-linux-web-001 test-linux-db-001 test-linux-app-001
super.roma ~ ln linux test-linux-web-001
[进入 server1 的 shell]
```

## MCP Bridge 的实现

### 核心代码（client.go）

```go
type ROMAClient struct {
    sshClient *ssh.Client  // SSH 连接到 ROMA
}

// 执行 ROMA 命令（非交互式）
func (c *ROMAClient) ExecuteCommand(command string) (string, error) {
    session, _ := c.sshClient.NewSession()
    defer session.Close()
    
    // ⭐ 关键：CombinedOutput 发送命令并获取输出
    output, err := session.CombinedOutput(command)
    return string(output), err
}

// 登录资源并执行命令
func (c *ROMAClient) LoginAndExecute(resourceType, identifier, command string) (string, error) {
    // 构建 ROMA ln 命令
    romaCmd := fmt.Sprintf(`ln -t %s %s "%s"`, resourceType, identifier, command)
    return c.ExecuteCommand(romaCmd)  // 执行并获取输出
}
```

### 工具映射（mappings.go）

```go
var toolMappings = map[string]ToolMapping{
    "list_resources": {
        Method:      "roma_ls",     // 使用 ROMA 的 ls 命令
        ROMACommand: "ls",
        // ...
    },
    
    "execute_command": {
        Method:      "roma_ln",     // 使用 ROMA 的 ln 命令
        ROMACommand: "ln",
        // ...
    },
    
    "get_disk_usage": {
        Method:      "roma_ln",
        Transform: func(args) {
            return map[string]interface{}{
                "command": "df -h",  // 自动转换为具体命令
            }
        },
    },
}
```

## 完整的数据流示例

```
用户在 Claude 中说: "查看 server1 的磁盘使用情况"
    ↓
┌─────────────────────────────────────────────────────────┐
│  Claude Desktop (AI 推理)                                │
│  理解意图 → 选择工具: get_disk_usage                     │
│  参数: {identifier: "test-linux-web-001", type: "linux"} │
└────────────┬────────────────────────────────────────────┘
             ↓ stdio (JSON-RPC)
┌─────────────────────────────────────────────────────────┐
│  MCP Bridge                                              │
│  1. 接收 MCP 请求                                        │
│  2. 查找工具映射: get_disk_usage → roma_ln               │
│  3. 转换参数: command = "df -h"                          │
│  4. 构建 SSH 命令: ln -t linux test-linux-web-001 "df -h"│
└────────────┬────────────────────────────────────────────┘
             ↓ SSH (tcp:2200)
┌─────────────────────────────────────────────────────────┐
│  ROMA 跳板机                                             │
│  1. SSH 认证: 验证 super 用户的公钥 ✅                   │
│  2. 解析命令: ln -t linux test-linux-web-001 "df -h"    │
│  3. 权限检查: super 是否有权限访问此资源 ✅              │
│  4. 审计日志: 记录操作到 access_logs 表 ✅               │
│  5. 查询数据库: 获取 test-linux-web-001 的 IP/凭证      │
│  6. SSH 连接: 连接到 192.168.1.100:22                   │
└────────────┬────────────────────────────────────────────┘
             ↓ SSH (tcp:22)
┌─────────────────────────────────────────────────────────┐
│  test-linux-web-001 (192.168.1.100)                     │
│  执行: df -h                                             │
│  输出:                                                   │
│  Filesystem      Size  Used Avail Use% Mounted on       │
│  /dev/sda1       100G   45G   50G  47% /                │
└────────────┬────────────────────────────────────────────┘
             ↓ stdout
┌─────────────────────────────────────────────────────────┐
│  ROMA 跳板机                                             │
│  收集输出 → 返回给 MCP Bridge                            │
└────────────┬────────────────────────────────────────────┘
             ↓ SSH 输出
┌─────────────────────────────────────────────────────────┐
│  MCP Bridge                                              │
│  接收输出 → 包装为 MCP 响应                              │
└────────────┬────────────────────────────────────────────┘
             ↓ stdio (JSON-RPC)
┌─────────────────────────────────────────────────────────┐
│  Claude Desktop                                          │
│  解析输出 → 生成自然语言回复:                            │
│  "server1 的磁盘使用情况如下：                           │
│   根分区 /dev/sda1 总容量 100GB，已使用 45GB (47%)..."   │
└─────────────────────────────────────────────────────────┘
```

## 安全性

### 认证链

```
1. Claude Desktop → MCP Bridge
   └─ 本地进程，stdio 通信 ✅

2. MCP Bridge → ROMA
   └─ SSH Key 认证 ✅
   └─ 私钥存储在用户本地 ~/.ssh/ ✅

3. ROMA → 目标服务器
   └─ ROMA 管理的凭证 ✅
   └─ 凭证加密存储在 ROMA 数据库 ✅
```

### 权限控制

```
所有操作都经过 ROMA 的统一权限检查：

- super 角色: 所有权限
- ops 角色: 可以使用资源，但不能删除
- trial 角色: 只能访问标记为 trial 的资源
- ordinary 角色: 只能访问普通资源（不包括 peripheral）

权限检查代码在 ROMA 中，MCP Bridge 无需关心！✅
```

### 审计日志

```
所有通过 MCP Bridge 的操作都记录在 ROMA 的 access_logs 表中：

SELECT * FROM access_logs 
WHERE user_id = (SELECT id FROM users WHERE username = 'super')
ORDER BY created_at DESC;

记录内容：
- 谁 (user_id)
- 在什么时间 (created_at)
- 做了什么 (action: execute_command, list_resources, etc.)
- 在哪个资源上 (resource_id)
- 结果如何 (status: success/failed)

MCP Bridge 无需维护审计日志！✅
```

## 性能

### 延迟分析

```
完整往返时间：

1. Claude → MCP Bridge (stdio): ~1ms
2. MCP Bridge → ROMA (SSH): ~10-50ms (局域网/广域网)
3. ROMA → 目标服务器 (SSH): ~10-50ms
4. 命令执行: 取决于命令本身
5. 返回路径: 同上

总延迟: ~20-100ms + 命令执行时间
```

### 资源占用

```
MCP Bridge:
- 内存: ~10-20MB
- CPU: <1% (空闲)
- 网络: 仅 SSH 连接

ROMA:
- 无额外负担（跳板机本职工作）
- 已有的 SSH Server
- 已有的权限和审计系统
```

## 总结

这个架构的核心思想：

```
📌 MCP Bridge = 轻量级协议转换器

职责：
✅ 监听 Claude 的 MCP 调用 (stdio)
✅ 转换为 ROMA SSH 命令
✅ 返回执行结果

不做：
❌ 不直接访问数据库
❌ 不直接 SSH 到目标服务器
❌ 不实现权限检查
❌ 不管理凭证
❌ 不记录审计日志

为什么？
→ 因为这些都是 ROMA 跳板机的核心功能！
→ 通过 SSH 连接到 ROMA，自动获得所有这些能力！
```

**这才是正确的架构！** 🎯

