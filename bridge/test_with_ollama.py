#!/usr/bin/env python3
"""
使用 Ollama 测试 ROMA MCP Bridge

使用方法:
1. 确保 Ollama 已安装并运行: ollama serve
2. 拉取模型: ollama pull llama3.2 或 ollama pull qwen2.5
3. 设置环境变量:
   export ROMA_SSH_HOST="10.2.2.230"
   export ROMA_SSH_PORT="2200"
   export ROMA_SSH_USER="super"
   export ROMA_SSH_KEY="$(cat ~/.ssh/id_rsa_ops_4096)"
4. 运行: python3 test_with_ollama.py
"""

import os
import json
import subprocess
import sys
import threading
import queue
import requests
import re
from typing import Dict, Any, List, Optional, Tuple
from difflib import SequenceMatcher

# Ollama API 配置
OLLAMA_BASE_URL = os.getenv("OLLAMA_BASE_URL", "http://192.168.6.115:11434")
OLLAMA_MODEL = os.getenv("OLLAMA_MODEL", "llama3.2")  # 推荐: llama3.2, qwen2.5, deepseek-r1:32b

# MCP Bridge 路径
MCP_BRIDGE_PATH = os.path.join(os.path.dirname(__file__), "roma-mcp-bridge")


class MCPBridge:
    """MCP Bridge 客户端"""
    
    def __init__(self):
        self.process = None
        self.tools = []
        self.initialized = False
        
    def start(self):
        """启动 MCP Bridge"""
        env = os.environ.copy()
        self.process = subprocess.Popen(
            [MCP_BRIDGE_PATH],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            env=env,
            bufsize=1
        )
        
        # 启动 stderr 读取线程
        self.stderr_queue = queue.Queue()
        threading.Thread(target=self._read_stderr, daemon=True).start()
        
        # 初始化 MCP
        self._initialize()
        
    def _read_stderr(self):
        """读取 stderr 输出（日志）"""
        for line in self.process.stderr:
            self.stderr_queue.put(line)
            print(f"[MCP] {line.strip()}", file=sys.stderr)
    
    def _initialize(self):
        """初始化 MCP 连接"""
        init_request = {
            "jsonrpc": "2.0",
            "id": 0,
            "method": "initialize",
            "params": {
                "protocolVersion": "2024-11-05",
                "capabilities": {
                    "tools": {}
                },
                "clientInfo": {
                    "name": "ollama-test-client",
                    "version": "1.0.0"
                }
            }
        }
        
        self._send_request(init_request)
        response = self._read_response()
        
        if response and "result" in response:
            self.tools = response["result"].get("serverInfo", {}).get("tools", [])
            self.initialized = True
            print(f"✅ MCP Bridge 初始化成功，发现 {len(self.tools)} 个工具")
        else:
            print("❌ MCP Bridge 初始化失败")
            sys.exit(1)
    
    def _send_request(self, request: Dict[str, Any]):
        """发送 MCP 请求"""
        request_json = json.dumps(request) + "\n"
        self.process.stdin.write(request_json)
        self.process.stdin.flush()
    
    def _read_response(self) -> Dict[str, Any]:
        """读取 MCP 响应"""
        line = self.process.stdout.readline()
        if line:
            return json.loads(line.strip())
        return None
    
    def list_tools(self) -> List[Dict[str, Any]]:
        """列出所有可用工具"""
        request = {
            "jsonrpc": "2.0",
            "id": 1,
            "method": "tools/list"
        }
        self._send_request(request)
        response = self._read_response()
        if response and "result" in response:
            return response["result"].get("tools", [])
        return []
    
    def call_tool(self, name: str, arguments: Dict[str, Any]) -> Dict[str, Any]:
        """调用 MCP 工具"""
        request = {
            "jsonrpc": "2.0",
            "id": 2,
            "method": "tools/call",
            "params": {
                "name": name,
                "arguments": arguments
            }
        }
        self._send_request(request)
        response = self._read_response()
        return response
    
    def stop(self):
        """停止 MCP Bridge"""
        if self.process:
            self.process.terminate()
            self.process.wait()


class OllamaClient:
    """Ollama 客户端"""
    
    def __init__(self, mcp_bridge: MCPBridge):
        self.mcp_bridge = mcp_bridge
        self.base_url = OLLAMA_BASE_URL
        self.model = OLLAMA_MODEL
        self.conversation_history = []  # 维护对话历史
        
    def _similarity(self, a: str, b: str) -> float:
        """计算两个字符串的相似度（0-1）"""
        # 标准化：转小写，移除空格和特殊字符
        a_norm = re.sub(r'[^a-z0-9]', '', a.lower())
        b_norm = re.sub(r'[^a-z0-9]', '', b.lower())
        return SequenceMatcher(None, a_norm, b_norm).ratio()
    
    def _find_similar_resource(self, resource_list: str, target: str, resource_type: str) -> Optional[str]:
        """Find the most similar resource name in the resource list"""
        if not resource_list or not target:
            return None
        
        # Normalize target: remove spaces, convert to lowercase
        target_norm = re.sub(r'[^a-z0-9-]', '', target.lower())
        
        # Parse resource list (assume one resource name per line, or other formats)
        lines = resource_list.strip().split('\n')
        resources = []
        for line in lines:
            # Extract resource name (usually first column or first word)
            parts = line.strip().split()
            if parts:
                # Try first column (hostname/name)
                resources.append(parts[0])
                # Also try second column if it looks like a name
                if len(parts) > 1 and not parts[1].replace('.', '').replace('-', '').isdigit():
                    resources.append(parts[1])
        
        if not resources:
            return None
        
        # Calculate similarity and find best match
        best_match = None
        best_score = 0.0
        
        for resource in resources:
            resource_norm = re.sub(r'[^a-z0-9-]', '', resource.lower())
            # Try multiple matching strategies
            score1 = self._similarity(target_norm, resource_norm)
            # Also check if target is contained in resource or vice versa
            score2 = 0.0
            if target_norm in resource_norm or resource_norm in target_norm:
                score2 = 0.8
            # Use the higher score
            score = max(score1, score2)
            
            if score > best_score:
                best_score = score
                best_match = resource
        
        # If similarity exceeds threshold, return matched resource
        if best_score > 0.5:  # 50% similarity threshold (lowered for better matching)
            return best_match
        
        return None
    
    def _handle_resource_not_found(self, tool_name: str, tool_args: Dict[str, Any], 
                                   error_message: str, messages: List[Dict]) -> Optional[Dict[str, Any]]:
        """Handle resource not found error, try to find similar resource"""
        # Check if it's a resource not found error
        error_lower = error_message.lower()
        if not any(phrase in error_lower for phrase in ["not found", "未找到", "resource not found", "不存在"]):
            return None
        
        # Extract resource type and identifier
        resource_type = tool_args.get("resource_type")
        identifier = tool_args.get("identifier")
        
        if not resource_type or not identifier:
            return None
        
        print(f"\n🔍 Resource '{identifier}' not found, searching for similar resources...")
        
        # List all resources of this type
        list_response = self.mcp_bridge.call_tool("list_resources", {
            "resource_type": resource_type
        })
        
        if list_response and "result" in list_response:
            result = list_response["result"]
            if "content" in result:
                content_text = result["content"][0].get("text", "") if isinstance(result["content"], list) else str(result["content"])
                
                # Find similar resource
                similar = self._find_similar_resource(content_text, identifier, resource_type)
                
                if similar:
                    print(f"✅ Found similar resource: '{similar}' (original: '{identifier}')")
                    # Update parameters and retry
                    tool_args["identifier"] = similar
                    return tool_args
                else:
                    print(f"❌ No similar resource found")
                    # Add resource list to messages for AI to choose
                    messages.append({
                        "role": "tool",
                        "name": "list_resources",
                        "content": f"Resource '{identifier}' not found. Available resources:\n{content_text}"
                    })
                    return None
        
        return None
    
    def _validate_and_fix_args(self, tool_name: str, tool_args: Dict[str, Any]) -> Dict[str, Any]:
        """验证并修复工具参数，自动补充缺失的必需参数"""
        # 获取工具定义
        tools = self.mcp_bridge.list_tools()
        tool_def = None
        for tool in tools:
            if tool["name"] == tool_name:
                tool_def = tool
                break
        
        if not tool_def:
            return tool_args
        
        # 获取必需参数
        required_params = tool_def.get("inputSchema", {}).get("required", [])
        
        # 检查并修复参数
        fixed_args = tool_args.copy()
        
        # 特殊处理：execute_database_query 必须包含 resource_type
        if tool_name == "execute_database_query" and "resource_type" not in fixed_args:
            fixed_args["resource_type"] = "database"
            print(f"   ⚠️  自动补充缺失参数: resource_type='database'")
        
        # 检查其他必需参数
        for param in required_params:
            if param not in fixed_args or fixed_args[param] is None:
                # 尝试从历史中推断
                if param == "resource_type" and "identifier" in fixed_args:
                    # 如果之前使用过某个资源，尝试推断类型
                    identifier = fixed_args.get("identifier", "")
                    if "mysql" in identifier.lower() or "postgres" in identifier.lower() or "redis" in identifier.lower():
                        fixed_args["resource_type"] = "database"
                        print(f"   ⚠️  自动补充缺失参数: resource_type='database' (从identifier推断)")
                    elif any(x in identifier.lower() for x in ["server", "host", "node"]):
                        fixed_args["resource_type"] = "linux"
                        print(f"   ⚠️  自动补充缺失参数: resource_type='linux' (从identifier推断)")
        
        return fixed_args
    
    def chat(self, user_message: str) -> str:
        """与 Ollama 对话，自动调用 MCP 工具（支持多步执行和历史回溯）"""
        # 添加用户消息到历史
        self.conversation_history.append({
            "role": "user",
            "content": user_message
        })
        
        # 获取可用工具
        tools = self.mcp_bridge.list_tools()
        
        # 构建工具定义（Ollama 函数调用格式）
        ollama_tools = []
        for tool in tools:
            ollama_tool = {
                "type": "function",
                "function": {
                    "name": tool["name"],
                    "description": tool.get("description", ""),
                    "parameters": {
                        "type": "object",
                        "properties": {},
                        "required": []
                    }
                }
            }
            
            # 转换参数定义
            for param in tool.get("inputSchema", {}).get("properties", {}).items():
                param_name, param_def = param
                ollama_tool["function"]["parameters"]["properties"][param_name] = {
                    "type": param_def.get("type", "string"),
                    "description": param_def.get("description", "")
                }
                if param_name in tool.get("inputSchema", {}).get("required", []):
                    ollama_tool["function"]["parameters"]["required"].append(param_name)
            
            ollama_tools.append(ollama_tool)
        
        # Build messages: system prompt + conversation history + current user message
        messages = [
            {
                "role": "system",
                "content": """You are an operations assistant that can manage system resources through ROMA jump server.

⚠️ CRITICAL: Strictly distinguish between two types of operations!

1. [ROMA Resource Info] - Query ROMA jump server's resource registry
   - Tools: list_resources, get_resource_info, get_current_user
   - Queries: Resource configuration (IP, port, username, etc.), resource list, user permissions
   - Examples: "what database resources are available", "links-mysql configuration"
   - Use when: Viewing resource list, viewing resource config, viewing user permissions

2. [Actual Data Query] - Query actual server/database data
   - Tools: execute_database_query, execute_command, execute_commands
   - Queries: Actual data in databases, actual data on servers
   - Examples: "what databases in links-mysql", "query user table data", "view system logs"
   - Use when: Executing SQL queries, executing system commands, viewing actual data

🔍 User Intent Detection Rules:
- User asks "what resources", "list resources", "resource info" → Use list_resources (ROMA resource info)
- User asks "what's in database", "query data", "execute SQL" → Use execute_database_query (actual data)
- User asks "what's on server", "execute command", "view logs" → Use execute_command (actual data)

📋 Database Query Workflow:
1. User says "what databases in links-mysql" → This is querying actual database data!
   - Should use: execute_database_query
   - Parameters: resource_type="database", identifier="links-mysql", query="SHOW databases;"
   - ❌ Don't use: list_resources (that queries ROMA resource info)

2. User says "what database resources are available" → This is querying ROMA resource info
   - Should use: list_resources
   - Parameters: resource_type="database"
   - Returns: All database resources registered in ROMA

💡 Context Awareness:
- Remember previous conversations and tool call results
- When user says "it", "them", "these two", etc., refer to previous query results
- If you previously queried data from a resource, you can directly use that resource name later

💡 Resource Name Matching:
- If resource name doesn't exist, first use list_resources to see available resources
- Resource names may contain hyphens (e.g., links-mysql), user might use spaces (e.g., links mysql)
- System will automatically match similar resource names

🔄 Multi-step Execution:
- Can call tools multiple times to complete a task
- If tool call fails, analyze error message, may need to query resource list first
- Supports up to 10 rounds of tool calls

🎯 Key Principles:
- ALWAYS execute tools automatically when user requests information - don't suggest, just do it!
- When tools are called, they execute automatically - you don't need to tell user to execute them
- After tool execution, provide a clear conclusion/summary based on the results
- Present results in a user-friendly format, not as code examples
- If user asks "view details" or "show information", directly call the appropriate tool and present results
- Always understand user intent before choosing tools
- When in doubt, query resource list first to find correct resource name
- Use execute_database_query for database data, list_resources for resource registry
- Maintain conversation context and reference previous results

📝 Response Format Requirements:
- Tools execute AUTOMATICALLY when called - you don't need to suggest execution
- After tool execution, you MUST provide a clear summary/conclusion based on the ACTUAL results
- Format results in readable format (tables, lists, bullet points)
- DO NOT show code examples or suggest commands - tools already executed, just show results
- DO NOT say "you can use..." or "you should use..." - tools already executed, just present results
- DO NOT suggest users to execute tools - tools execute automatically
- Always end with a clear conclusion about what was found
- If results are long, summarize key points but still provide the data
- When user asks "view details" or "show information", the tool already executed - just present the results"""
            }
        ]
        
        # 添加历史对话（保留最近20轮，避免上下文过长）
        history_to_include = self.conversation_history[-20:] if len(self.conversation_history) > 20 else self.conversation_history
        messages.extend(history_to_include)
        
        max_iterations = 10  # 最多执行10轮工具调用
        iteration = 0
        
        while iteration < max_iterations:
            iteration += 1
            if iteration > 1:
                print(f"\n🔄 第 {iteration} 轮工具调用...")
            
            # 调用 Ollama API
            response = requests.post(
                f"{self.base_url}/api/chat",
                json={
                    "model": self.model,
                    "messages": messages,
                    "tools": ollama_tools if ollama_tools else None,
                    "stream": False
                },
                timeout=60
            )
            
            if response.status_code != 200:
                error_text = response.text
                if "does not support tools" in error_text or "tools" in error_text.lower():
                    return f"""❌ 模型 {self.model} 不支持 tools（函数调用）功能

💡 建议使用支持 tools 的模型：
   - llama3.2 (推荐)
   - llama3.1
   - qwen2.5
   - deepseek-r1:32b (如果支持的话)

使用方法：
  export OLLAMA_MODEL="llama3.2"
  或
  ollama pull llama3.2

错误详情: {error_text}"""
                return f"❌ Ollama API 错误: {response.status_code} - {error_text}"
            
            result = response.json()
            assistant_message = result.get("message", {})
            content = assistant_message.get("content", "")
            
            # 检查是否有工具调用
            tool_calls = assistant_message.get("tool_calls", [])
            if not tool_calls:
                # 没有更多工具调用，返回最终回复
                return content
            
            # 执行工具调用
            assistant_message = {
                "role": "assistant",
                "content": content,
                "tool_calls": tool_calls
            }
            messages.append(assistant_message)
            # 添加到历史记录（但不包含 tool_calls，因为历史中只需要内容）
            self.conversation_history.append({
                "role": "assistant",
                "content": content
            })
            
            has_tool_results = False
            for tool_call in tool_calls:
                tool_name = tool_call["function"]["name"]
                # 处理 arguments：可能是字符串或字典
                arguments = tool_call["function"].get("arguments", {})
                if isinstance(arguments, str):
                    tool_args = json.loads(arguments)
                elif isinstance(arguments, dict):
                    tool_args = arguments
                else:
                    tool_args = {}
                
                print(f"\n🔧 调用工具: {tool_name}")
                
                # 验证并修复参数
                tool_args = self._validate_and_fix_args(tool_name, tool_args)
                print(f"   参数: {json.dumps(tool_args, indent=2, ensure_ascii=False)}")
                
                # 调用 MCP 工具
                mcp_response = self.mcp_bridge.call_tool(tool_name, tool_args)
                
                if mcp_response and "result" in mcp_response:
                    tool_result = mcp_response["result"]
                    if "content" in tool_result:
                        content_text = tool_result["content"][0].get("text", "") if isinstance(tool_result["content"], list) else str(tool_result["content"])
                        
                        # 检查是否是错误（资源未找到）
                        if "error" in tool_result or "not found" in content_text.lower() or "未找到" in content_text:
                            # 尝试智能匹配资源
                            corrected_args = self._handle_resource_not_found(
                                tool_name, tool_args, content_text, messages
                            )
                            if corrected_args:
                                # 使用修正后的参数重试
                                print(f"\n🔄 使用修正后的资源名称重试...")
                                mcp_response = self.mcp_bridge.call_tool(tool_name, corrected_args)
                                if mcp_response and "result" in mcp_response:
                                    tool_result = mcp_response["result"]
                                    if "content" in tool_result:
                                        content_text = tool_result["content"][0].get("text", "") if isinstance(tool_result["content"], list) else str(tool_result["content"])
                        
                        print(f"✅ 工具执行成功")
                        if len(content_text) > 200:
                            print(f"   结果: {content_text[:200]}...")
                        else:
                            print(f"   结果: {content_text}")
                        
                        # 将结果添加到消息中
                        tool_message = {
                            "role": "tool",
                            "name": tool_name,
                            "content": content_text
                        }
                        messages.append(tool_message)
                        # 同时添加到历史记录
                        self.conversation_history.append(tool_message)
                        has_tool_results = True
                    else:
                        error_msg = str(tool_result.get("error", tool_result))
                        print(f"❌ 工具执行失败: {error_msg}")
                        error_message = {
                            "role": "tool",
                            "name": tool_name,
                            "content": f"错误: {error_msg}"
                        }
                        messages.append(error_message)
                        self.conversation_history.append(error_message)
                        has_tool_results = True
                else:
                    error_msg = str(mcp_response) if mcp_response else "未知错误"
                    print(f"❌ MCP 调用失败: {error_msg}")
                    error_message = {
                        "role": "tool",
                        "name": tool_name,
                        "content": f"错误: {error_msg}"
                    }
                    messages.append(error_message)
                    self.conversation_history.append(error_message)
                    has_tool_results = True
            
            # 如果没有工具结果，退出循环
            if not has_tool_results:
                break
        
        # 如果达到最大迭代次数，返回当前内容
        if iteration >= max_iterations:
            print(f"\n⚠️ Reached maximum iterations ({max_iterations}), stopping tool calls")
        
        # 确保AI给出最终回复（如果只有工具调用没有文本回复，强制获取一次）
        if not content or content.strip() == "":
            print(f"\n💬 Getting final response from AI...")
            # 如果只有工具调用没有文本回复，再调用一次获取最终回复
            response = requests.post(
                f"{self.base_url}/api/chat",
                json={
                    "model": self.model,
                    "messages": messages,
                    "stream": False
                },
                timeout=60
            )
            if response.status_code == 200:
                result = response.json()
                content = result.get("message", {}).get("content", "")
        
        # 将最终回复添加到历史
        if content:
            self.conversation_history.append({
                "role": "assistant",
                "content": content
            })
        
        return content


def main():
    """主函数"""
    print("=" * 60)
    print("ROMA MCP Bridge - Ollama 测试工具")
    print("=" * 60)
    print()
    
    # 检查环境变量
    required_vars = ["ROMA_SSH_HOST", "ROMA_SSH_USER", "ROMA_SSH_KEY"]
    missing_vars = [var for var in required_vars if not os.getenv(var)]
    if missing_vars:
        print(f"❌ 缺少必需的环境变量: {', '.join(missing_vars)}")
        print("\n请设置环境变量:")
        print("  export ROMA_SSH_HOST=\"10.2.2.230\"")
        print("  export ROMA_SSH_PORT=\"2200\"")
        print("  export ROMA_SSH_USER=\"super\"")
        print("  export ROMA_SSH_KEY=\"$(cat ~/~/.ssh/id_rsa_ops_4096)\"")
        sys.exit(1)
    
    # 检查 MCP Bridge
    if not os.path.exists(MCP_BRIDGE_PATH):
        print(f"❌ MCP Bridge 不存在: {MCP_BRIDGE_PATH}")
        print("请先编译: cd mcp/bridge && go build -o roma-mcp-bridge")
        sys.exit(1)
    
    # 检查 Ollama
    try:
        response = requests.get(f"{OLLAMA_BASE_URL}/api/tags", timeout=5)
        if response.status_code != 200:
            print(f"❌ Ollama 未运行，请先启动: ollama serve")
            sys.exit(1)
    except Exception as e:
        print(f"❌ 无法连接到 Ollama ({OLLAMA_BASE_URL}): {e}")
        print("请确保 Ollama 已运行: ollama serve")
        sys.exit(1)
    
    print(f"✅ Ollama 连接成功 ({OLLAMA_BASE_URL})")
    print(f"✅ 使用模型: {OLLAMA_MODEL}")
    print()
    print("💡 提示: 如果模型不支持 tools，请使用支持函数调用的模型：")
    print("   - llama3.2 (推荐): ollama pull llama3.2")
    print("   - qwen2.5: ollama pull qwen2.5")
    print("   - 或设置环境变量: export OLLAMA_MODEL=\"llama3.2\"")
    print()
    
    # 启动 MCP Bridge
    print("🚀 启动 MCP Bridge...")
    mcp_bridge = MCPBridge()
    try:
        mcp_bridge.start()
        
        # 列出工具
        tools = mcp_bridge.list_tools()
        print(f"\n📋 可用工具 ({len(tools)} 个):")
        for tool in tools[:5]:  # 只显示前5个
            print(f"   - {tool['name']}: {tool.get('description', '')[:50]}...")
        if len(tools) > 5:
            print(f"   ... 还有 {len(tools) - 5} 个工具")
        print()
        
        # 启动 Ollama 客户端
        ollama = OllamaClient(mcp_bridge)
        
        # 交互式对话
        print("💬 开始对话（输入 'quit' 或 'exit' 退出）")
        print("-" * 60)
        
        while True:
            try:
                user_input = input("\n你: ").strip()
                if not user_input:
                    continue
                
                if user_input.lower() in ["quit", "exit", "q"]:
                    break
                
                print("\n🤔 思考中...")
                response = ollama.chat(user_input)
                print(f"\n助手: {response}")
                
            except KeyboardInterrupt:
                break
            except Exception as e:
                print(f"\n❌ 错误: {e}")
        
    finally:
        print("\n\n🛑 正在关闭 MCP Bridge...")
        mcp_bridge.stop()
        print("✅ 已退出")


if __name__ == "__main__":
    main()

