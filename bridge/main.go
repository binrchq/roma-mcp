package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"binrc.com/roma/mcp/bridge/mappings"
)

var (
	bridgeVersion = "dev"
	bridgeName    = "roma-mcp-bridge"
)

func main() {
	// 配置日志（输出到 stderr，因为 stdout 用于 MCP 通信）
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	if err := run(); err != nil {
		log.Fatal().Err(err).Msg("MCP Bridge 启动失败")
	}
}

func run() error {
	// 从环境变量读取配置
	romaHost := os.Getenv("ROMA_SSH_HOST")
	if romaHost == "" {
		romaHost = "localhost" // 默认值
	}

	romaPort := 2200 // ROMA 跳板机默认端口
	if portStr := os.Getenv("ROMA_SSH_PORT"); portStr != "" {
		fmt.Sscanf(portStr, "%d", &romaPort)
	}

	romaUser := os.Getenv("ROMA_SSH_USER")
	if romaUser == "" {
		return fmt.Errorf("环境变量 ROMA_SSH_USER 未设置")
	}

	romaKey := os.Getenv("ROMA_SSH_KEY")
	if romaKey == "" {
		return fmt.Errorf("环境变量 ROMA_SSH_KEY 未设置（私钥内容）")
	}

	log.Info().
		Str("host", romaHost).
		Int("port", romaPort).
		Str("user", romaUser).
		Str("version", bridgeVersion).
		Msg("ROMA MCP Bridge 启动中...")

	// 创建 ROMA SSH 客户端
	client, err := NewROMAClient(romaHost, romaPort, romaUser, romaKey)
	if err != nil {
		return fmt.Errorf("连接 ROMA 失败: %w", err)
	}
	defer client.Close()

	// 创建 MCP 服务器
	s := server.NewMCPServer(
		bridgeName,
		bridgeVersion,
		server.WithToolCapabilities(true),
	)

	// 注册所有工具
	registerTools(s, client)

	toolMappings := mappings.GetAllTools()
	log.Info().Msgf("Registered %d MCP tools", len(toolMappings))
	log.Info().Msg("等待来自 Claude Desktop 的连接...")

	// 启动 stdio 传输（阻塞直到进程结束）
	if err := server.ServeStdio(s); err != nil {
		return fmt.Errorf("MCP Bridge 运行错误: %w", err)
	}

	return nil
}

// registerTools 注册所有 MCP 工具
func registerTools(s *server.MCPServer, client *ROMAClient) {
	// 获取所有工具映射（从分离的映射文件中）
	toolMappings := mappings.GetAllTools()

	// 遍历所有工具映射
	for toolName, mapping := range toolMappings {
		// 创建工具定义
		tool := createToolDefinition(toolName, mapping)

		// 创建处理器（闭包捕获 toolName 和 mapping）
		handler := createToolHandler(client, toolName, mapping)

		// 注册工具
		s.AddTool(tool, handler)

		log.Debug().
			Str("tool", toolName).
			Str("roma_command", mapping.ROMACommand).
			Msg("工具已注册")
	}
}

// createToolDefinition 创建工具定义
func createToolDefinition(toolName string, mapping mappings.ToolMapping) mcp.Tool {
	options := []mcp.ToolOption{
		mcp.WithDescription(mapping.Description),
	}

	// 添加参数定义
	for _, param := range mapping.Parameters {
		switch param.Type {
		case "string":
			paramOpts := []mcp.PropertyOption{
				mcp.Description(param.Description),
			}
			if param.Required {
				paramOpts = append(paramOpts, mcp.Required())
			}
			if len(param.Enum) > 0 {
				paramOpts = append(paramOpts, mcp.Enum(param.Enum...))
			}
			options = append(options, mcp.WithString(param.Name, paramOpts...))

		case "number":
			paramOpts := []mcp.PropertyOption{
				mcp.Description(param.Description),
			}
			if param.Required {
				paramOpts = append(paramOpts, mcp.Required())
			}
			options = append(options, mcp.WithNumber(param.Name, paramOpts...))

		case "boolean":
			paramOpts := []mcp.PropertyOption{
				mcp.Description(param.Description),
			}
			if param.Required {
				paramOpts = append(paramOpts, mcp.Required())
			}
			options = append(options, mcp.WithBoolean(param.Name, paramOpts...))

		case "object":
			paramOpts := []mcp.PropertyOption{
				mcp.Description(param.Description),
			}
			if param.Required {
				paramOpts = append(paramOpts, mcp.Required())
			}
			options = append(options, mcp.WithObject(param.Name, paramOpts...))

		case "array":
			paramOpts := []mcp.PropertyOption{
				mcp.Description(param.Description),
			}
			if param.Required {
				paramOpts = append(paramOpts, mcp.Required())
			}
			options = append(options, mcp.WithArray(param.Name, paramOpts...))
		}
	}

	return mcp.NewTool(toolName, options...)
}

// createToolHandler 创建工具处理器
func createToolHandler(client *ROMAClient, toolName string, mapping mappings.ToolMapping) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		log.Info().
			Str("tool", toolName).
			Interface("arguments", request.Params.Arguments).
			Msg("收到工具调用请求")

		// 类型断言参数
		argsMap, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("参数格式错误"), nil
		}

		// 转换参数（如果有转换函数）
		args := argsMap
		if mapping.Transform != nil {
			args = mapping.Transform(args)
		}

		// 执行 ROMA 命令
		var output string
		var err error

		switch mapping.Method {
		case "roma_ln":
			// 使用 ln 命令登录资源并执行命令
			resourceType, _ := args["resource_type"].(string)
			identifier, _ := args["identifier"].(string)
			command, _ := args["command"].(string)
			output, err = client.LoginAndExecute(resourceType, identifier, command)

		case "roma_ls":
			// 使用 ls 命令列出资源
			resourceType, _ := args["resource_type"].(string)
			detailed, _ := args["detailed"].(bool)
			identifier, hasIdentifier := args["identifier"].(string)

			if hasIdentifier && identifier != "" {
				// 如果有 identifier，获取特定资源的详细信息
				// 先列出所有资源，然后过滤
				if detailed {
					output, err = client.ListResourcesDetailed(resourceType)
				} else {
					output, err = client.ListResources(resourceType)
				}
				if err == nil && output != "" {
					// 简单过滤：查找包含 identifier 的行
					lines := strings.Split(output, "\n")
					var filteredLines []string
					for _, line := range lines {
						if strings.Contains(line, identifier) {
							filteredLines = append(filteredLines, line)
						}
					}
					if len(filteredLines) > 0 {
						output = strings.Join(filteredLines, "\n")
					} else {
						output = fmt.Sprintf("未找到资源: %s", identifier)
					}
				}
			} else {
				// 没有 identifier，列出所有资源
				if detailed {
					output, err = client.ListResourcesDetailed(resourceType)
				} else {
					output, err = client.ListResources(resourceType)
				}
			}

		case "roma_command":
			// 直接执行 ROMA 命令
			command, _ := args["command"].(string)
			output, err = client.ExecuteCommand(command)

		case "roma_whoami":
			// 获取当前用户信息
			output, err = client.GetWhoami()

		case "roma_scp_upload":
			// SCP 上传文件
			localPath, _ := args["local_path"].(string)
			resourceType, _ := args["resource_type"].(string)
			identifier, _ := args["identifier"].(string)
			remotePath, _ := args["remote_path"].(string)
			output, err = client.CopyFileToResource(localPath, resourceType, identifier, remotePath)

		case "roma_scp_download":
			// SCP 下载文件
			resourceType, _ := args["resource_type"].(string)
			identifier, _ := args["identifier"].(string)
			remotePath, _ := args["remote_path"].(string)
			localPath, _ := args["local_path"].(string)
			output, err = client.CopyFileFromResource(resourceType, identifier, remotePath, localPath)

		default:
			err = fmt.Errorf("不支持的方法类型: %s", mapping.Method)
		}

		if err != nil {
			log.Error().
				Err(err).
				Str("tool", toolName).
				Msg("ROMA 命令执行失败")
			return mcp.NewToolResultError(fmt.Sprintf("命令执行失败: %v", err)), nil
		}

		log.Info().
			Str("tool", toolName).
			Msg("工具调用成功")

		return mcp.NewToolResultText(output), nil
	}
}
