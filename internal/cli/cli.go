package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/menghongfei/1panel-cli/internal/config"
	"github.com/menghongfei/1panel-cli/internal/panel"
	"github.com/spf13/cobra"
)

func NewRootCommand(configDir, version string) *cobra.Command {
	var showVersion bool
	cmd := &cobra.Command{
		Use:           "1panel-cli",
		Short:         "1Panel command line helper",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Fprintf(cmd.OutOrStdout(), "1panel-cli %s\n", version)
			}
		},
	}
	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "显示版本信息")
	cmd.AddCommand(newAuthCommand(configDir))
	cmd.AddCommand(newStatusCommand(configDir))
	cmd.AddCommand(newComposeCommand(configDir))
	return cmd
}

func newAuthCommand(configDir string) *cobra.Command {
	return &cobra.Command{
		Use:   "auth",
		Short: "保存 1Panel 地址和 API Token",
		RunE: func(cmd *cobra.Command, args []string) error {
			reader := bufio.NewReader(cmd.InOrStdin())

			address, err := prompt(cmd.OutOrStdout(), reader, "请输入 1Panel 地址: ")
			if err != nil {
				return err
			}
			token, err := prompt(cmd.OutOrStdout(), reader, "请输入 1Panel API Token: ")
			if err != nil {
				return err
			}
			address = strings.TrimRight(address, "/")
			if address == "" {
				return fmt.Errorf("1Panel 地址不能为空")
			}
			if token == "" {
				return fmt.Errorf("1Panel API Token 不能为空")
			}

			if err := config.Save(configDir, config.Config{Address: address, Token: token}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "认证信息已保存: %s\n", configDir)
			return nil
		},
	}
}

func newStatusCommand(configDir string) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "查看当前用户登录状态",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(configDir)
			if err != nil {
				if config.IsNotConfigured(err) {
					fmt.Fprintln(cmd.OutOrStdout(), "未登录")
					fmt.Fprintln(cmd.OutOrStdout(), "请先执行: 1panel-cli auth")
					return nil
				}
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "已登录")
			fmt.Fprintf(cmd.OutOrStdout(), "1Panel 地址: %s\n", cfg.Address)
			return nil
		},
	}
}

func newComposeCommand(configDir string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "compose",
		Short: "管理 1Panel Docker Compose 编排",
	}
	cmd.AddCommand(newComposeListCommand(configDir))
	cmd.AddCommand(newComposeTestCommand(configDir))
	cmd.AddCommand(newComposeCreateCommand(configDir))
	cmd.AddCommand(newComposeUpdateCommand(configDir))
	cmd.AddCommand(newComposeEnvCommand(configDir))
	for _, op := range []string{"up", "start", "restart", "stop", "down", "delete"} {
		cmd.AddCommand(newComposeOperateCommand(configDir, op))
	}
	return cmd
}

func newComposeListCommand(configDir string) *cobra.Command {
	var page, pageSize int
	var info string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "查询 Compose 编排列表",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadClient(configDir)
			if err != nil {
				return err
			}
			result, err := client.SearchCompose(page, pageSize, info)
			if err != nil {
				return err
			}
			return printRedactedSearchResult(cmd.OutOrStdout(), result)
		},
	}
	cmd.Flags().IntVar(&page, "page", 1, "页码")
	cmd.Flags().IntVar(&pageSize, "page-size", 20, "每页数量")
	cmd.Flags().StringVar(&info, "info", "", "搜索关键词")
	return cmd
}

func newComposeTestCommand(configDir string) *cobra.Command {
	var name, filePath, envFile string
	var forcePull bool
	cmd := &cobra.Command{
		Use:   "test --name NAME --file docker-compose.yml",
		Short: "检测 Compose 文件格式",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadClient(configDir)
			if err != nil {
				return err
			}
			file, env, err := readComposeInputs(filePath, envFile)
			if err != nil {
				return err
			}
			ok, err := client.TestCompose(panel.ComposeCreate{Name: name, From: "edit", File: file, Env: env, ForcePull: forcePull})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "compose 格式检测结果: %v\n", ok)
			return nil
		},
	}
	addComposeFileFlags(cmd, &name, &filePath, &envFile, &forcePull)
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newComposeCreateCommand(configDir string) *cobra.Command {
	var name, filePath, envFile, path string
	var forcePull bool
	cmd := &cobra.Command{
		Use:   "create --name NAME --file docker-compose.yml [--path DIR]",
		Short: "创建并部署 Compose 编排",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadClient(configDir)
			if err != nil {
				return err
			}
			file, env, err := readComposeInputs(filePath, envFile)
			if err != nil {
				return err
			}
			if err := client.CreateCompose(panel.ComposeCreate{Name: name, From: "edit", File: file, Path: path, Env: env, ForcePull: forcePull}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "已创建 compose: %s\n", name)
			return nil
		},
	}
	addComposeFileFlags(cmd, &name, &filePath, &envFile, &forcePull)
	cmd.Flags().StringVar(&path, "path", "", "1Panel 服务器上的编排目录，可选")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newComposeUpdateCommand(configDir string) *cobra.Command {
	var name, filePath, envFile, path, detailPath string
	var forcePull bool
	cmd := &cobra.Command{
		Use:   "update --name NAME --path COMPOSE_PATH --file docker-compose.yml",
		Short: "更新 1Panel 创建的 Compose 编排",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadClient(configDir)
			if err != nil {
				return err
			}
			file, env, err := readComposeInputs(filePath, envFile)
			if err != nil {
				return err
			}
			if err := client.UpdateCompose(panel.ComposeUpdate{Name: name, Path: path, DetailPath: detailPath, Content: file, Env: env, ForcePull: forcePull}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "已更新 compose: %s\n", name)
			return nil
		},
	}
	addComposeFileFlags(cmd, &name, &filePath, &envFile, &forcePull)
	cmd.Flags().StringVar(&path, "path", "", "1Panel 中记录的 compose path")
	cmd.Flags().StringVar(&detailPath, "detail-path", "", "compose 详情路径，可选")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("path")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newComposeOperateCommand(configDir, operation string) *cobra.Command {
	var name, path string
	var withFile, force bool
	cmd := &cobra.Command{
		Use:   operation + " --name NAME",
		Short: "执行 compose " + operation,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadClient(configDir)
			if err != nil {
				return err
			}
			if err := client.OperateCompose(panel.ComposeOperation{Name: name, Operation: operation, Path: path, WithFile: withFile, Force: force}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "compose %s 已提交: %s\n", operation, name)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Compose 名称")
	cmd.Flags().StringVar(&path, "path", "", "Compose 路径，可选")
	cmd.Flags().BoolVar(&withFile, "with-file", false, "删除时同时删除文件")
	cmd.Flags().BoolVar(&force, "force", false, "强制操作")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newComposeEnvCommand(configDir string) *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "env --path COMPOSE_PATH",
		Short: "读取 Compose 环境变量",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := loadClient(configDir)
			if err != nil {
				return err
			}
			result, err := client.LoadComposeEnv(path)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), string(result))
			return nil
		},
	}
	cmd.Flags().StringVar(&path, "path", "", "Compose 路径")
	_ = cmd.MarkFlagRequired("path")
	return cmd
}

func addComposeFileFlags(cmd *cobra.Command, name, filePath, envFile *string, forcePull *bool) {
	cmd.Flags().StringVar(name, "name", "", "Compose 名称")
	cmd.Flags().StringVarP(filePath, "file", "f", "", "docker-compose.yml 文件路径")
	cmd.Flags().StringVar(envFile, "env-file", "", "环境变量文件路径，可选")
	cmd.Flags().BoolVar(forcePull, "force-pull", false, "部署前强制拉取镜像")
}

func loadClient(configDir string) (*panel.Client, error) {
	cfg, err := config.Load(configDir)
	if err != nil {
		if config.IsNotConfigured(err) {
			return nil, fmt.Errorf("未登录，请先执行: 1panel-cli auth")
		}
		return nil, err
	}
	return panel.NewClient(cfg.Address, cfg.Token), nil
}

func readComposeInputs(filePath, envFile string) (string, string, error) {
	file, err := os.ReadFile(filePath)
	if err != nil {
		return "", "", fmt.Errorf("读取 compose 文件失败: %w", err)
	}
	var env []byte
	if envFile != "" {
		env, err = os.ReadFile(envFile)
		if err != nil {
			return "", "", fmt.Errorf("读取 env 文件失败: %w", err)
		}
	}
	return string(file), string(env), nil
}

func printJSON(out io.Writer, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(data))
	return err
}

func printRedactedSearchResult(out io.Writer, result panel.SearchResult) error {
	var items []map[string]any
	if len(result.Items) > 0 {
		_ = json.Unmarshal(result.Items, &items)
	}
	for _, item := range items {
		delete(item, "env")
	}
	return printJSON(out, map[string]any{"total": result.Total, "items": items})
}

func prompt(out io.Writer, reader *bufio.Reader, label string) (string, error) {
	fmt.Fprint(out, label)
	text, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimSpace(text), nil
}
