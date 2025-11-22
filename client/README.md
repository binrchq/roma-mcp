# ROMA MCP 测试客户端

> **重要说明**：此客户端仅用于测试和调试 MCP Bridge  
> 生产环境请使用 AI 工具（Claude Desktop、Continue、Cursor 等）

## 什么是这个工具？

这是一个简单的命令行工具，用于测试 `roma-mcp-bridge` 的功能。它可以：
- ✅ 验证 MCP Bridge 是否正常工作
- ✅ 测试各个 MCP 工具的功能
- ✅ 调试工具参数和返回值
- ❌ **不适合**生产环境或最终用户使用

## 正确的 MCP 使用方式

### 生产环境（推荐）⭐

```
运维人员 → AI 工具 (Claude/Continue/Cursor) → roma-mcp-bridge → ROMA 跳板机
         (自然语言)                            (stdio)         (SSH)
```

**配置 AI 工具** (以 Claude Desktop 为例):
```json
{
  "mcpServers": {
    "roma": {
      "command": "/usr/sourcecode/roma/mcp/bridge/roma-mcp-bridge",
      "env": {
        "ROMA_SSH_HOST": "10.2.2.230",
        "ROMA_SSH_PORT": "2200",
        "ROMA_SSH_USER": "super",
        "ROMA_SSH_KEY": "-----BEGIN OPENSSH PRIVATE KEY-----\n...\n-----END OPENSSH PRIVATE KEY-----"
      }
    }
  }
}
```

详细配置请参考：[mcp/bridge/README.md](../bridge/README.md)

### 测试/调试（本工具）

仅用于开发和调试时快速测试 MCP Bridge 功能。

## 构建

```bash
cd /usr/sourcecode/roma/mcp/client
./build.sh
```

## 使用方法

### 前置条件

1. ROMA 主程序必须运行：
```bash
go run cmd/roma/main.go -c configs/config.toml
```

2. MCP Bridge 已构建：
```bash
cd mcp/bridge
go build -o roma-mcp-bridge
```

3. 配置环境变量：
```bash
export ROMA_SSH_HOST="10.2.2.230"
export ROMA_SSH_PORT="2200"
export ROMA_SSH_USER="super"
export ROMA_SSH_KEY="$(cat ~/.ssh/roma_key)"
```

### 交互模式

```bash
./mcp/client/mcp-client -i
```

在交互模式中：
```
mcp> list_resources
mcp> execute_command identifier=test-linux-web-001 command="uptime"
mcp> whoami
mcp> help
mcp> quit
```

### 单次命令

```bash
# 列出资源
./mcp/client/mcp-client -tool list_resources -args '{"resource_type":"linux"}'

# 执行远程命令
./mcp/client/mcp-client -tool execute_command -args '{
  "resource_type":"linux",
  "identifier":"test-linux-web-001",
  "command":"df -h"
}'

# 获取磁盘使用
./mcp/client/mcp-client -tool get_disk_usage -args '{
  "resource_type":"linux",
  "identifier":"test-linux-web-001"
}'
```

## 命令行参数

```
  -server <path>     MCP Bridge 路径（默认: ./mcp/bridge/roma-mcp-bridge）
  -i                 交互模式
  -tool <name>       工具名称
  -args <json>       工具参数（JSON 格式）
```

## 可用工具

### 资源管理
- `list_resources` - 列出资源
- `execute_command` - 执行命令

### 系统信息
- `whoami` - 当前用户信息
- `get_history` - 命令历史

### 便捷工具
- `get_disk_usage` - 磁盘使用情况
- `get_process_list` - 进程列表
- `get_memory_usage` - 内存使用
- `get_cpu_info` - CPU 信息
- `get_network_info` - 网络信息
- `get_uptime` - 运行时间
- `get_system_info` - 系统信息

完整列表请查看 [bridge/mappings.go](../bridge/mappings.go)

## 测试示例

### 测试列出资源
```bash
./mcp/client/mcp-client -tool list_resources -args '{"resource_type":"linux"}'
```

### 测试远程执行
```bash
./mcp/client/mcp-client -tool execute_command -args '{
  "resource_type":"linux",
  "identifier":"test-linux-web-001",
  "command":"uptime"
}'
```

### 测试便捷工具
```bash
./mcp/client/mcp-client -tool get_disk_usage -args '{
  "resource_type":"linux",
  "identifier":"test-linux-web-001"
}'
```

## 故障排除

### 错误：无法启动 MCP Bridge

**原因**：MCP Bridge 未构建或路径错误

**解决**：
```bash
# 构建 Bridge
cd mcp/bridge
go build -o roma-mcp-bridge

# 检查文件是否存在
ls -la mcp/bridge/roma-mcp-bridge

# 使用正确路径
./mcp/client/mcp-client -server mcp/bridge/roma-mcp-bridge -i
```

### 错误：SSH 连接失败

**原因**：环境变量未设置或 ROMA 不可访问

**解决**：
```bash
# 设置环境变量
export ROMA_SSH_HOST="10.2.2.230"
export ROMA_SSH_PORT="2200"
export ROMA_SSH_USER="super"
export ROMA_SSH_KEY="$(cat ~/.ssh/roma_key)"

# 测试 SSH 连接
ssh $ROMA_SSH_USER@$ROMA_SSH_HOST -p $ROMA_SSH_PORT "ls"
```

### 工具调用失败

**检查**：
1. ROMA 跳板机是否运行
2. SSH 认证是否成功
3. 是否有相应的资源和权限

## 与 AI 工具的区别

| 特性 | 此测试工具 | AI 工具 (Claude等) |
|------|-----------|-------------------|
| 用途 | 调试/测试 | 生产使用 |
| 接口 | 命令行 | 自然语言 |
| 便利性 | 需要知道工具名和参数 | AI 自动选择工具 |
| 智能性 | 无 | AI 理解意图 |
| 推荐度 | 开发阶段 | 生产环境 ⭐ |

## 下一步

### 如果你是开发者
1. 使用此工具测试 MCP Bridge 功能
2. 验证工具返回的数据格式
3. 调试工具参数

### 如果你是运维人员
1. **不要使用此工具**
2. 配置 AI 工具（Claude Desktop/Continue/Cursor）
3. 用自然语言与 AI 对话完成运维任务

详细指南：[mcp/bridge/README.md](../bridge/README.md)

## 相关文档

- [MCP Bridge 使用指南](../bridge/README.md) ⭐ 推荐
- [MCP Bridge 架构说明](../bridge/ARCHITECTURE.md)
- [MCP 官方文档](https://modelcontextprotocol.io/)
- [ROMA 项目文档](../../README.md)
