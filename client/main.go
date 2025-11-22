package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const (
	clientName    = "roma-mcp-client"
	clientVersion = "1.0.0"
)

var (
	mcpServerPath string
	interactive   bool
	tool          string
	args          string
)

func init() {
	flag.StringVar(&mcpServerPath, "server", "./mcp/bridge/roma-mcp-bridge", "MCP Bridge 可执行文件路径")
	flag.BoolVar(&interactive, "i", false, "交互模式")
	flag.StringVar(&tool, "tool", "", "要调用的工具名称")
	flag.StringVar(&args, "args", "{}", "工具参数（JSON 格式）")
	flag.Parse()
}

func main() {
	fmt.Printf("=== %s v%s (测试/调试工具) ===\n\n", clientName, clientVersion)
	fmt.Println("注意：此客户端仅用于测试和调试 MCP 服务器")
	fmt.Println("生产环境请使用 AI 工具（Claude Desktop、Continue 等）")
	fmt.Println("")

	if interactive {
		runInteractive()
	} else if tool != "" {
		runCommand(tool, args)
	} else {
		fmt.Println("用法:")
		fmt.Println("  交互模式: mcp-client -i")
		fmt.Println("  单次调用: mcp-client -tool <tool_name> -args '<json_args>'")
		fmt.Println("")
		fmt.Println("参数:")
		fmt.Println("  -server <path>     MCP Bridge 路径（默认: ./mcp/bridge/roma-mcp-bridge）")
		fmt.Println("  -i                 交互模式")
		fmt.Println("  -tool <name>       工具名称")
		fmt.Println("  -args <json>       工具参数（JSON 格式）")
		fmt.Println("")
		fmt.Println("示例:")
		fmt.Println(`  mcp-client -tool list_resources -args '{"resource_type":"linux"}'`)
		fmt.Println(`  mcp-client -tool get_system_info -args '{}'`)
		fmt.Println(`  mcp-client -i`)
		fmt.Println("")
		fmt.Println("生产环境配置（AI 工具）:")
		fmt.Println("  请参考: mcp/bridge/README.md")
		os.Exit(1)
	}
}

func runInteractive() {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("  MCP 测试客户端 - 交互模式")
	fmt.Println("  输入命令或 'help' 查看帮助，'quit' 退出")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("mcp> ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if line == "quit" || line == "exit" {
			fmt.Println("再见!")
			break
		}

		if line == "help" {
			showHelp()
			continue
		}

		// 解析命令: tool_name arg1=val1 arg2=val2
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		toolName := parts[0]
		argsMap := make(map[string]interface{})

		// 解析参数
		for i := 1; i < len(parts); i++ {
			kv := strings.SplitN(parts[i], "=", 2)
			if len(kv) == 2 {
				argsMap[kv[0]] = kv[1]
			}
		}

		argsJSON, _ := json.Marshal(argsMap)
		runCommand(toolName, string(argsJSON))
		fmt.Println("")
	}
}

func runCommand(toolName, argsJSON string) {
	// 构建 MCP 请求
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      toolName,
			"arguments": json.RawMessage(argsJSON),
		},
	}

	requestJSON, err := json.Marshal(request)
	if err != nil {
		fmt.Printf("错误: 无法构建请求: %v\n", err)
		return
	}

	// 启动 MCP 服务器进程（stdio 模式）
	cmd := exec.Command(mcpServerPath)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		fmt.Printf("错误: 无法创建 stdin pipe: %v\n", err)
		return
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Printf("错误: 无法创建 stdout pipe: %v\n", err)
		return
	}

	if err := cmd.Start(); err != nil {
		fmt.Printf("错误: 无法启动 MCP 服务器: %v\n", err)
		fmt.Println("")
		fmt.Println("提示:")
		fmt.Println("  1. 确保 MCP Bridge 已构建: cd mcp/bridge && go build -o roma-mcp-bridge")
		fmt.Println("  2. 确保 roma 主程序正在运行: go run cmd/roma/main.go")
		fmt.Println("  3. 使用 -server 参数指定正确路径")
		return
	}

	// 发送初始化请求
	initRequest := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      0,
		"method":  "initialize",
		"params": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"clientInfo": map[string]interface{}{
				"name":    clientName,
				"version": clientVersion,
			},
		},
	}

	initJSON, _ := json.Marshal(initRequest)
	fmt.Fprintf(stdin, "%s\n", initJSON)

	// 读取初始化响应
	scanner := bufio.NewScanner(stdout)
	if scanner.Scan() {
		var initResp map[string]interface{}
		json.Unmarshal(scanner.Bytes(), &initResp)
		// fmt.Printf("初始化响应: %s\n\n", scanner.Text())
	}

	// 发送工具调用请求
	fmt.Fprintf(stdin, "%s\n", requestJSON)

	// 读取响应
	if scanner.Scan() {
		processResponse(scanner.Bytes())
	}

	stdin.Close()

	// 等待进程结束
	cmd.Process.Kill()
	cmd.Wait()
}

func processResponse(responseBytes []byte) {
	var response map[string]interface{}
	if err := json.Unmarshal(responseBytes, &response); err != nil {
		fmt.Printf("错误: 无法解析响应: %v\n", err)
		fmt.Printf("原始响应: %s\n", string(responseBytes))
		return
	}

	// 格式化输出
	if result, ok := response["result"].(map[string]interface{}); ok {
		if content, ok := result["content"].([]interface{}); ok && len(content) > 0 {
			if textContent, ok := content[0].(map[string]interface{}); ok {
				if text, ok := textContent["text"].(string); ok {
					fmt.Println("结果:")
					fmt.Println(text)
				}
			}
		}
	} else if errObj, ok := response["error"].(map[string]interface{}); ok {
		fmt.Printf("错误: %v\n", errObj["message"])
	} else {
		// 输出完整响应
		prettyJSON, _ := json.MarshalIndent(response, "", "  ")
		fmt.Println(string(prettyJSON))
	}
}

func showHelp() {
	fmt.Println("")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("  命令帮助")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("")
	fmt.Println("基本命令:")
	fmt.Println("  help                           显示此帮助")
	fmt.Println("  quit, exit                     退出程序")
	fmt.Println("")
	fmt.Println("常用工具:")
	fmt.Println("  list_resources resource_type=<type>")
	fmt.Println("                                 列出资源")
	fmt.Println("  get_resource resource_type=<type> identifier=<id>")
	fmt.Println("                                 获取资源详情")
	fmt.Println("  execute_command resource_type=<type> identifier=<id> command=<cmd>")
	fmt.Println("                                 执行远程命令")
	fmt.Println("  list_users                     列出所有用户")
	fmt.Println("  get_system_info                获取系统信息")
	fmt.Println("")
	fmt.Println("示例:")
	fmt.Println(`  list_resources resource_type=linux`)
	fmt.Println(`  execute_command resource_type=linux identifier=web-1 command="uptime"`)
	fmt.Println("")
	fmt.Println("更多工具请参考: mcp/bridge/README.md")
	fmt.Println("")
}

// 从 MCP 服务器读取所有可用的消息
func readAllMessages(reader io.Reader) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
}
