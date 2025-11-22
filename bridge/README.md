# ROMA MCP Bridge

**轻量级 MCP 桥接器** - 连接 Claude Desktop 和 ROMA 跳板机

## 架构（正确版本）✅

```
Claude Desktop
      ↓ stdio (JSON-RPC)
MCP Bridge (本程序，~5MB)
      ↓ SSH 连接（端口 2200）
ROMA 跳板机 (SSH Server)
      ├─ 执行 ROMA 命令：ln, ls, whoami, etc.
      ├─ 权限检查 ✅
      ├─ 审计日志 ✅
      └─ SSH 到目标服务器
            ↓
      目标服务器 / 数据库 / 网络设备
```

## 关键设计

✅ **SSH 连接到 ROMA 跳板机**：就像用户手动 SSH 一样  
✅ **使用 ROMA 的命令**：`ln`, `ls`, `whoami`, `history` 等  
✅ **完全复用 ROMA**：权限、审计、凭证管理全部由 ROMA 处理  
✅ **轻量级**：只有 SSH 客户端逻辑，~500 行代码  
✅ **统一入口**：所有操作都经过 ROMA 的统一审计  

## 快速开始

### 1. 准备 SSH 私钥

```bash
# 生成密钥对（如果还没有）
ssh-keygen -t rsa -b 4096 -f ~/.ssh/roma_mcp_key

# 将公钥添加到 ROMA
# 在 ROMA Web UI 或数据库中为用户配置公钥
```

### 2. 编译

```bash
cd /usr/sourcecode/roma/mcp/bridge
go mod tidy
go build -o roma-mcp-bridge

# 查看大小
ls -lh roma-mcp-bridge
# 预期: ~8-10MB
```

### 3. 配置环境变量

```bash
# ROMA SSH 地址（必需）
export ROMA_SSH_HOST="10.2.2.230"  # ROMA 跳板机地址
export ROMA_SSH_PORT="2200"         # ROMA SSH 端口（默认 2200）

# ROMA SSH 用户（必需）
export ROMA_SSH_USER="super"        # 您的 ROMA 用户名

# ROMA SSH 私钥（必需）
export ROMA_SSH_KEY="$(cat ~/.ssh/roma_mcp_key)"  # 私钥内容
```

### 4. 测试运行

```bash
./roma-mcp-bridge
```

应该看到：

```
INFO 已连接到 ROMA 跳板机 host=10.2.2.230 port=2200 user=super
INFO 已注册 12 个 MCP 工具
INFO 等待来自 Claude Desktop 的连接...
```

## 使用示例

### SCP 文件传输示例

**上传文件到服务器**：

在 Claude 中说：
```
请将本地文件 1.1 上传到服务器 server-1 的 /tmp 目录
```

Claude 会自动调用 `copy_file_to_resource` 工具：
- `local_path`: `/path/to/1.1`（Claude 会解析文件路径）
- `resource_type`: `linux`
- `identifier`: `server-1`
- `remote_path`: `/tmp/1.1`

**下载文件**：

在 Claude 中说：
```
请从服务器 server-1 的 /tmp/1.1 下载到本地
```

Claude 会自动调用 `copy_file_from_resource` 工具。

### 5. 配置 Claude Desktop

编辑 `~/.config/Claude/claude_desktop_config.json`：

```json
{
  "mcpServers": {
    "roma": {
      "command": "/usr/sourcecode/roma/mcp/bridge/roma-mcp-bridge",
      "env": {
        "ROMA_SSH_HOST": "10.2.2.230",
        "ROMA_SSH_PORT": "2200",
        "ROMA_SSH_USER": "super",
        "ROMA_SSH_KEY": "-----BEGIN OPENSSH PRIVATE KEY-----\n您的私钥内容\n-----END OPENSSH PRIVATE KEY-----"
      }
    }
  }
}
```

### 6. 重启 Claude Desktop

完全退出并重新启动 Claude Desktop，MCP Bridge 会自动启动。

## 工具分类说明

**重要**：MCP Bridge 的工具分为两大类，请严格区分：

### 1. ROMA 资源信息查询工具 🔍

这些工具查询的是 **ROMA 跳板机中管理的资源信息**，不是实际服务器/数据库的数据。

- **查询内容**：资源的配置信息、元数据、连接信息等
- **数据来源**：ROMA 资源管理系统
- **典型场景**：
  - 查看有哪些服务器/数据库资源
  - 查看资源的 IP、端口、用户名等配置
  - 查看当前用户的权限和角色

**工具列表**：
- `list_resources` - 列出 ROMA 中指定类型的所有资源
- `get_resource_info` - 获取指定资源的详细信息
- `get_current_user` - 获取当前 ROMA 用户信息和权限
- `get_command_history` - 获取 ROMA 命令历史记录

### 2. 实际数据查询工具 💻

这些工具查询的是 **实际终端/数据库的数据**，不是 ROMA 资源信息。

- **查询内容**：服务器上的实际数据、数据库中的实际数据
- **数据来源**：实际的服务器、数据库、网络设备
- **典型场景**：
  - 查看服务器上的系统日志、错误信息
  - 查询数据库中的表数据
  - 检查磁盘使用情况、进程列表等

**工具列表**：
- `execute_command` - 在服务器上执行 Shell 命令
- `execute_database_query` - 在数据库上执行 SQL 查询
- `execute_commands` - 执行多个命令
- `copy_file_to_resource` / `copy_file_from_resource` - 文件传输
- `get_disk_usage` - 获取磁盘使用情况（实际数据）
- `get_process_list` - 获取进程列表（实际数据）
- `get_memory_usage` - 获取内存使用情况（实际数据）
- `get_cpu_info` - 获取 CPU 信息（实际数据）
- `get_network_info` - 获取网络信息（实际数据）
- `get_uptime` - 获取运行时间（实际数据）
- `get_system_info` - 获取系统信息（实际数据）

### 使用建议

- **想查看有哪些资源可用** → 使用 `list_resources`（ROMA 资源信息）
- **想查看资源的配置信息** → 使用 `get_resource_info`（ROMA 资源信息）
- **想查看服务器上的日志** → 使用 `execute_command`（实际数据）
- **想查询数据库数据** → 使用 `execute_database_query`（实际数据）

## 工具列表

### ROMA 资源信息查询工具
- `list_resources` - 列出 ROMA 中指定类型的所有资源（ROMA 命令：`ls`）
- `get_resource_info` - 获取指定资源的详细信息（ROMA 命令：`ls -l`）
- `get_current_user` - 获取当前 ROMA 用户信息和权限（ROMA 命令：`whoami`）
- `get_command_history` - 获取 ROMA 命令历史记录（ROMA 命令：`history`）

### 实际数据查询工具
- `execute_command` - 在服务器上执行任意 Shell 命令（ROMA 命令：`ln -t TYPE RESOURCE -- COMMAND`）
- `execute_database_query` - 在数据库上执行 SQL 查询（ROMA 命令：`ln -t database RESOURCE -- QUERY`）
- `execute_commands` - 执行多个命令（自动组合）

### 文件传输 (SCP)
- `copy_file_to_resource` - 上传文件到资源
  - 参数：`local_path`, `resource_type`, `identifier`, `remote_path`
  - 示例：将本地文件 `1.1` 上传到服务器 `server-1` 的 `/tmp` 目录
- `copy_file_from_resource` - 从资源下载文件
  - 参数：`resource_type`, `identifier`, `remote_path`, `local_path`

### 系统信息
- `whoami` - 当前用户信息（ROMA 命令：`whoami`）
- `get_history` - 命令历史（ROMA 命令：`history`）

### 便捷工具
- `get_disk_usage` - 磁盘使用情况
- `get_process_list` - 进程列表
- `get_memory_usage` - 内存使用情况
- `get_cpu_info` - CPU 信息
- `get_network_info` - 网络信息
- `get_uptime` - 运行时间和负载
- `get_system_info` - 系统详细信息

## ROMA 跳板机的命令支持

ROMA 支持 **非交互式命令执行**，可以在 SSH 连接时直接传递命令：

```bash
# 交互式模式（不带命令）
ssh super@roma -p 2200
> ls linux              # 进入交互式 shell

# 非交互式模式（带命令）✅
ssh super@roma -p 2200 "ls"                    # 直接执行并退出
ssh super@roma -p 2200 "ls linux"              # 列出 Linux 资源
ssh super@roma -p 2200 "ln linux server1 'df -h'"  # 在 server1 上执行命令
```

**工作流程**：
1. ROMA 的 `SessionHandler` 检测 `RawCommand()`
2. 如果有命令 → 执行并输出结果，然后退出
3. 如果没有命令 → 进入交互式 TUI

这正是 MCP Bridge 需要的！

## 工作原理

### MCP 到 ROMA 命令的转换

#### 示例 1：列出资源

```
MCP 请求:
{
  "tool": "list_resources",
  "arguments": {
    "resource_type": "linux"
  }
}
    ↓ Bridge 转换
ROMA SSH 命令:
ls linux
    ↓ ROMA 执行并返回
输出:
server1    192.168.1.100    running
server2    192.168.1.101    running
server3    192.168.1.102    stopped
```

#### 示例 2：执行命令

```
MCP 请求:
{
  "tool": "execute_command",
  "arguments": {
    "resource_type": "linux",
    "identifier": "server1",
    "command": "df -h"
  }
}
    ↓ Bridge 转换
ROMA SSH 命令:
ln -t linux server1 "df -h"
    ↓ ROMA 执行
1. ROMA 检查权限 ✅
2. ROMA 记录审计日志 ✅
3. ROMA SSH 到 server1 ✅
4. 执行 df -h ✅
5. 返回输出 ✅
    ↓ 返回给 Claude
输出:
Filesystem      Size  Used Avail Use% Mounted on
/dev/sda1       100G   45G   50G  47% /
/dev/sdb1       500G  200G  280G  42% /data
```

### Claude Desktop 完整流程

```
用户: "查看 server1 的磁盘使用情况"
  ↓
Claude Desktop (AI 理解)
  → 选择工具: get_disk_usage
  → 参数: {identifier: "server1", resource_type: "linux"}
  ↓ stdio
MCP Bridge
  → SSH 到 ROMA: ln -t linux server1 "df -h"
  ↓
ROMA 跳板机
  ✅ 认证: super 用户
  ✅ 权限检查: 是否有 server1 的使用权限
  ✅ 审计日志: 记录操作
  → SSH 到 server1
  ↓
server1 执行 df -h
  ↓ 输出
ROMA 收集输出
  ↓ 返回
MCP Bridge 接收
  ↓ stdio
Claude Desktop
  ↓ 理解并格式化
展示给用户: "server1 的磁盘使用情况如下..."
```

## 优势

| 特性 | 通过 HTTP API | 通过 SSH（本方案）|
|------|--------------|------------------|
| 架构复杂度 | 需要 HTTP Server 运行 | 只需 SSH 到 ROMA |
| 认证方式 | API Key | SSH Key（更安全）|
| 权限控制 | 需要 HTTP 层实现 | ✅ 完全复用 ROMA |
| 审计日志 | 需要单独记录 | ✅ 完全复用 ROMA |
| 维护成本 | 两套系统 | ✅ 只维护 ROMA |
| 用户体验 | 一致 | ✅ 完全一致 |
| 延迟 | HTTP + SSH | SSH only（更低）|

## 安全性

```
✅ SSH Key 认证（比 API Key 更安全）
✅ 所有操作都经过 ROMA 的权限检查
✅ 统一的审计日志（在 ROMA 中）
✅ 不直接访问目标服务器（通过 ROMA 跳板）
✅ 不需要存储数据库凭证（ROMA 管理）
✅ 不需要存储目标服务器凭证（ROMA 管理）
```

## 配置示例

### 使用文件中的私钥

```json
{
  "mcpServers": {
    "roma": {
      "command": "/opt/roma/bin/roma-mcp-bridge",
      "env": {
        "ROMA_SSH_HOST": "roma.example.com",
        "ROMA_SSH_PORT": "2200",
        "ROMA_SSH_USER": "ops_user",
        "ROMA_SSH_KEY_FILE": "/home/user/.ssh/roma_key"
      }
    }
  }
}
```

### 生产环境（使用域名）

```json
{
  "mcpServers": {
    "roma": {
      "command": "/opt/roma/bin/roma-mcp-bridge",
      "env": {
        "ROMA_SSH_HOST": "roma.prod.example.com",
        "ROMA_SSH_PORT": "22",
        "ROMA_SSH_USER": "ai_assistant",
        "ROMA_SSH_KEY": "$(cat ~/.ssh/roma_prod_key)"
      }
    }
  }
}
```

## 故障排查

### 问题 1：SSH 连接失败

```
ERROR 连接 ROMA 失败: SSH 连接失败: dial tcp: i/o timeout
```

**解决**：
1. 检查 ROMA 跳板机是否可达：`telnet 10.2.2.230 2200`
2. 检查防火墙规则
3. 确认 ROMA SSH 服务正在运行

### 问题 2：认证失败

```
ERROR 连接 ROMA 失败: SSH 连接失败: ssh: handshake failed
```

**解决**：
1. 检查私钥格式是否正确
2. 确认公钥已添加到 ROMA 用户配置中
3. 检查私钥权限：`chmod 600 ~/.ssh/roma_key`

### 问题 3：权限不足

```
ERROR 命令执行失败: permission denied
```

**解决**：
1. 在 ROMA 中检查用户角色和权限
2. 使用 `whoami` 工具查看当前权限
3. 联系管理员分配资源权限

### 问题 4：命令执行失败

```
ERROR 命令执行失败: resource not found
```

**解决**：
1. 使用 `list_resources` 确认资源存在
2. 检查资源标识符是否正确
3. 确认资源状态是否 running

## 开发调试

### 查看 ROMA 命令日志

```bash
# SSH 到 ROMA 并查看历史
ssh super@10.2.2.230 -p 2200 -i ~/.ssh/roma_key
> history
```

### 测试 ROMA 命令

```bash
# 手动测试命令
ssh super@10.2.2.230 -p 2200 -i ~/.ssh/roma_key "ls linux"
ssh super@10.2.2.230 -p 2200 -i ~/.ssh/roma_key 'ln -t linux server1 "uptime"'
```

### 查看 Bridge 日志

```bash
# macOS
tail -f ~/Library/Logs/Claude/mcp*.log

# Linux
tail -f ~/.local/state/Claude/logs/mcp*.log
```

## 添加新工具

只需在 `mappings.go` 中添加：

```go
"your_new_tool": {
    Method:      "roma_ln",
    ROMACommand: "ln",
    Description: "工具描述",
    Parameters: []ParameterDef{
        {
            Name:        "identifier",
            Type:        "string",
            Description: "资源标识符",
            Required:    true,
        },
    },
    Transform: func(args map[string]interface{}) map[string]interface{} {
        return map[string]interface{}{
            "resource_type": "linux",
            "identifier":    args["identifier"],
            "command":       "your_command_here",
        }
    },
}
```

## 性能

- **连接建立**：~100ms
- **命令执行**：取决于目标服务器响应时间
- **内存占用**：~10-20MB
- **CPU 占用**：几乎为 0（空闲时）

## 文件结构

```
mcp/bridge/
├── main.go         # 主程序（~200 行）
├── client.go       # SSH 客户端（~150 行）
├── types.go        # 类型定义（~20 行）
├── mappings.go     # 工具映射（~180 行）
├── go.mod          # Go 模块
└── README.md       # 本文件
```

总计：约 550 行纯 Go 代码

## 对比旧版

| 维度 | 旧版（独立服务）| 新版（SSH Bridge）|
|------|----------------|-------------------|
| 二进制大小 | ~50MB | ~8MB |
| 内存占用 | ~100MB | ~15MB |
| 代码行数 | ~4000 行 | ~550 行 |
| 依赖 | 数据库 + SSH | 仅 SSH |
| 维护 | 复杂 | 简单 |
| 权限管理 | 重复实现 | ✅ 复用 ROMA |
| 审计日志 | 独立系统 | ✅ 统一在 ROMA |

## 许可证

MIT License

## 总结

这才是 MCP Bridge 应该有的样子：
- ✅ 轻量级（~500 行代码）
- ✅ SSH 连接到 ROMA 跳板机
- ✅ 使用 ROMA 的命令（ln, ls, etc.）
- ✅ 完全复用 ROMA 的所有功能
- ✅ 统一的权限和审计
