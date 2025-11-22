#!/bin/bash

# ROMA MCP 客户端构建脚本

set -e

echo "=== 构建 ROMA MCP 客户端 ==="
echo ""

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

echo "项目根目录: $PROJECT_ROOT"
echo "构建目录: $SCRIPT_DIR"
echo ""

# 切换到项目根目录
cd "$PROJECT_ROOT"

# 构建客户端
echo "正在构建 mcp-client..."
go build -o "$SCRIPT_DIR/mcp-client" "$SCRIPT_DIR/main.go"

if [ $? -eq 0 ]; then
    echo ""
    echo "✓ 构建成功！"
    echo ""
    echo "可执行文件: $SCRIPT_DIR/mcp-client"
    echo ""
    echo "使用方法:"
    echo "  1. 交互模式:"
    echo "     ./mcp/client/mcp-client -i"
    echo ""
    echo "  2. 单次调用:"
    echo "     ./mcp/client/mcp-client -tool list_resources -args '{\"resource_type\":\"linux\"}'"
    echo ""
    echo "  3. 指定服务器路径:"
    echo "     ./mcp/client/mcp-client -server ./mcp/bridge/roma-mcp-bridge -i"
    echo ""
else
    echo ""
    echo "✗ 构建失败"
    exit 1
fi

