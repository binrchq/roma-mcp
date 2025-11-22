#!/bin/bash

# ROMA MCP 客户端测试示例
# 注意：此工具仅用于测试，生产环境请使用 AI 工具

CLIENT="./mcp/client/mcp-client"
SERVER="./mcp/bridge/roma-mcp-bridge"

echo "================================================"
echo "  ROMA MCP 客户端测试示例"
echo "  （仅用于调试，生产请使用 AI 工具）"
echo "================================================"
echo ""

# 检查客户端是否存在
if [ ! -f "$CLIENT" ]; then
    echo "❌ 错误: 找不到客户端程序"
    echo "   请先运行: ./mcp/client/build.sh"
    exit 1
fi

# 检查服务器是否存在
if [ ! -f "$SERVER" ]; then
    echo "⚠️  警告: 找不到 MCP 服务器"
    echo "   请先构建: cd mcp/bridge && go build -o roma-mcp-bridge"
    echo ""
fi

# 检查 roma 是否运行
if ! pgrep -f "go run.*roma" > /dev/null && ! pgrep -f "cmd/roma/main" > /dev/null; then
    echo "⚠️  警告: roma 主程序可能未运行"
    echo "   请先启动: go run cmd/roma/main.go"
    echo ""
fi

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "测试 1: 获取系统信息"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
$CLIENT -server "$SERVER" -tool get_system_info -args '{}'
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "测试 2: 列出 Linux 资源"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
$CLIENT -server "$SERVER" -tool list_resources -args '{"resource_type":"linux"}'
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "测试 3: 列出数据库资源"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
$CLIENT -server "$SERVER" -tool list_resources -args '{"resource_type":"database"}'
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "测试 4: 列出所有用户"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
$CLIENT -server "$SERVER" -tool list_users -args '{}'
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "测试 5: 列出所有角色"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
$CLIENT -server "$SERVER" -tool list_roles -args '{}'
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

echo ""
echo "================================================"
echo "  测试完成！"
echo "================================================"
echo ""
echo "✅ 如果测试成功，说明 MCP 服务器工作正常"
echo ""
echo "📝 下一步（生产环境）："
echo "   1. 配置 AI 工具（Claude Desktop 等）"
echo "   2. 用自然语言与 AI 对话管理服务器"
echo ""
echo "📖 详细配置指南："
echo "   mcp/bridge/README.md"
echo ""
echo "💡 提示：使用交互模式进行更多测试："
echo "   $CLIENT -i"
echo ""
