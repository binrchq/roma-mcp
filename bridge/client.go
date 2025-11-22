package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/rs/zerolog/log"
)

// ROMAClient ROMA SSH 客户端
type ROMAClient struct {
	host       string
	port       int
	username   string
	privateKey string

	sshClient *ssh.Client
}

// NewROMAClient 创建新的 ROMA SSH 客户端
func NewROMAClient(host string, port int, username, privateKey string) (*ROMAClient, error) {
	client := &ROMAClient{
		host:       host,
		port:       port,
		username:   username,
		privateKey: privateKey,
	}

	// 建立 SSH 连接
	if err := client.connect(); err != nil {
		return nil, fmt.Errorf("连接 ROMA 失败: %w", err)
	}

	log.Info().
		Str("host", host).
		Int("port", port).
		Str("user", username).
		Msg("已连接到 ROMA 跳板机")

	return client, nil
}

// connect 建立 SSH 连接
func (c *ROMAClient) connect() error {
	// 解析私钥
	signer, err := ssh.ParsePrivateKey([]byte(c.privateKey))
	if err != nil {
		return fmt.Errorf("解析私钥失败: %w", err)
	}

	// SSH 客户端配置
	config := &ssh.ClientConfig{
		User: c.username,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // 生产环境应该验证 host key
		Timeout:         10 * time.Second,
	}

	// 连接
	addr := fmt.Sprintf("%s:%d", c.host, c.port)
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return fmt.Errorf("SSH 连接失败: %w", err)
	}

	c.sshClient = client
	return nil
}

// ExecuteCommand 在 ROMA 跳板机上执行命令
func (c *ROMAClient) ExecuteCommand(command string) (string, error) {
	// 创建会话
	session, err := c.sshClient.NewSession()
	if err != nil {
		return "", fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	log.Debug().
		Str("command", command).
		Msg("执行 ROMA 命令")

	// 执行命令并获取输出
	output, err := session.CombinedOutput(command)
	if err != nil {
		return "", fmt.Errorf("命令执行失败: %w, 输出: %s", err, string(output))
	}

	return string(output), nil
}

// ListResources 列出资源（使用 ls 命令）
func (c *ROMAClient) ListResources(resourceType string) (string, error) {
	// 使用 ls 命令列出资源，不加 -l 参数（默认只显示名称）
	// 如果需要详细信息，可以使用 ls -l
	cmd := fmt.Sprintf("ls %s", resourceType)
	return c.ExecuteCommand(cmd)
}

// ListResourcesDetailed 列出资源的详细信息（使用 ls -l 命令）
func (c *ROMAClient) ListResourcesDetailed(resourceType string) (string, error) {
	cmd := fmt.Sprintf("ls -l %s", resourceType)
	return c.ExecuteCommand(cmd)
}

// LoginAndExecute 登录资源并执行命令（使用 ln 命令）
func (c *ROMAClient) LoginAndExecute(resourceType, identifier, command string) (string, error) {
	// ROMA 命令格式: ln -t linux server1 -- df -h (kubectl 风格，不需要引号)
	romaCmd := fmt.Sprintf(`ln -t %s %s -- %s`, resourceType, identifier, command)
	return c.ExecuteCommand(romaCmd)
}

// GetWhoami 获取当前用户信息
func (c *ROMAClient) GetWhoami() (string, error) {
	return c.ExecuteCommand("whoami")
}

// GetHistory 获取命令历史
func (c *ROMAClient) GetHistory() (string, error) {
	return c.ExecuteCommand("history")
}

// UseResourceType 切换资源类型
func (c *ROMAClient) UseResourceType(resourceType string) (string, error) {
	cmd := fmt.Sprintf("use %s", resourceType)
	return c.ExecuteCommand(cmd)
}

// Close 关闭连接
func (c *ROMAClient) Close() error {
	if c.sshClient != nil {
		return c.sshClient.Close()
	}
	return nil
}

// InteractiveSession 创建交互式会话（用于复杂交互）
func (c *ROMAClient) InteractiveSession() (*ssh.Session, error) {
	return c.sshClient.NewSession()
}

// ExecuteWithStdin 执行命令并通过 stdin 传入数据
func (c *ROMAClient) ExecuteWithStdin(command string, stdin io.Reader) (string, error) {
	session, err := c.sshClient.NewSession()
	if err != nil {
		return "", fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 设置 stdin
	session.Stdin = stdin

	// 执行命令
	output, err := session.CombinedOutput(command)
	if err != nil {
		return "", fmt.Errorf("命令执行失败: %w", err)
	}

	return string(output), nil
}

// writePrivateKeyToTempFile 将私钥内容写入临时文件并返回文件路径
func (c *ROMAClient) writePrivateKeyToTempFile() (string, error) {
	tmpFile, err := os.CreateTemp("", "roma-mcp-key-*.pem")
	if err != nil {
		return "", fmt.Errorf("创建临时文件失败: %w", err)
	}

	if _, err := tmpFile.WriteString(c.privateKey); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		return "", fmt.Errorf("写入私钥失败: %w", err)
	}

	if err := tmpFile.Chmod(0600); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		return "", fmt.Errorf("设置私钥文件权限失败: %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpFile.Name())
		return "", fmt.Errorf("关闭临时文件失败: %w", err)
	}

	return tmpFile.Name(), nil
}

// CopyFileToResource 通过 SCP 上传文件到资源
// 使用本地 scp 命令: scp -P port -i key local_path user@host:user@identifier:/remote/path
func (c *ROMAClient) CopyFileToResource(localPath, resourceType, identifier, remotePath string) (string, error) {
	// 检查本地文件是否存在
	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		return "", fmt.Errorf("本地文件不存在: %s", localPath)
	}

	// 将私钥写入临时文件
	keyFile, err := c.writePrivateKeyToTempFile()
	if err != nil {
		return "", err
	}
	defer os.Remove(keyFile) // 清理临时文件

	// 构建远程路径格式: user@jumpserver:user@identifier:/remote/path
	remoteTarget := fmt.Sprintf("%s@%s:%s@%s:%s",
		c.username, c.host, // user@jumpserver
		c.username, identifier, // user@identifier (ROMA 会自动解析)
		remotePath,
	)

	// 使用本地 scp 命令
	scpArgs := []string{
		"-P", fmt.Sprintf("%d", c.port),
		"-i", keyFile,
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		localPath,
		remoteTarget,
	}

	log.Debug().
		Strs("args", scpArgs).
		Str("local_path", localPath).
		Str("remote_path", remotePath).
		Msg("执行 SCP 上传")

	cmd := exec.Command("scp", scpArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("SCP 上传失败: %w, 输出: %s", err, string(output))
	}

	return string(output), nil
}

// CopyFileFromResource 通过 SCP 从资源下载文件
// 使用本地 scp 命令: scp -P port -i key user@host:user@identifier:/remote/path local_path
func (c *ROMAClient) CopyFileFromResource(resourceType, identifier, remotePath, localPath string) (string, error) {
	// 确保本地目录存在
	localDir := filepath.Dir(localPath)
	if err := os.MkdirAll(localDir, 0755); err != nil {
		return "", fmt.Errorf("创建本地目录失败: %w", err)
	}

	// 将私钥写入临时文件
	keyFile, err := c.writePrivateKeyToTempFile()
	if err != nil {
		return "", err
	}
	defer os.Remove(keyFile) // 清理临时文件

	// 构建远程路径格式: user@jumpserver:user@identifier:/remote/path
	remoteSource := fmt.Sprintf("%s@%s:%s@%s:%s",
		c.username, c.host, // user@jumpserver
		c.username, identifier, // user@identifier
		remotePath,
	)

	// 使用本地 scp 命令
	scpArgs := []string{
		"-P", fmt.Sprintf("%d", c.port),
		"-i", keyFile,
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
		remoteSource,
		localPath,
	}

	log.Debug().
		Strs("args", scpArgs).
		Str("remote_path", remotePath).
		Str("local_path", localPath).
		Msg("执行 SCP 下载")

	cmd := exec.Command("scp", scpArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("SCP 下载失败: %w, 输出: %s", err, string(output))
	}

	return string(output), nil
}
