// 主题 9：cobra 命令框架 + gh 三件套  节 24-25
package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

// ──────────────────────────────────────────────────────────────────────────────
// 24. cobra 命令框架（读懂 gh 的关键）
//   - cobra.Command 是命令树；每节点有 Use/Short/Long/Run/RunE + Flags + 子命令。
//   - RunE 返回 error；SilenceErrors/SilenceUsage=true 让 gh 自己处理错误。
//   - 这里用 SetArgs 模拟命令行参数，使 Execute 可运行可验证。
// ──────────────────────────────────────────────────────────────────────────────
func s24_cobra() {
	header(24, "cobra")
	var env string
	root := &cobra.Command{
		Use:           "ops",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	deploy := &cobra.Command{
		Use:  "deploy <app>",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("  deploy %s to %s\n", args[0], env)
			return nil
		},
	}
	deploy.Flags().StringVarP(&env, "env", "e", "prod", "target environment")
	root.AddCommand(deploy)
	root.SetArgs([]string{"deploy", "billing", "-e", "staging"})
	_ = root.Execute()
}

// ──────────────────────────────────────────────────────────────────────────────
// 25. gh 三件套（Factory/Options+NewCmdX+runX）—— 写自己运维 CLI 的范本
//   - runF func(*Options) error 是测试钩子：测试时传 mock 跳过真实逻辑，只验 flag 解析。
//   - 这套约定是 gh 全工程可测试性的根基。
// ──────────────────────────────────────────────────────────────────────────────
type DeployOptions struct {
	App string
	Env string
}

func NewCmdDeploy(runF func(*DeployOptions) error) *cobra.Command {
	opts := &DeployOptions{}
	cmd := &cobra.Command{
		Use:  "deploy <app>",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts.App = args[0] // 把位置参数填进 opts
			if runF != nil {
				return runF(opts) // 测试钩子
			}
			return deployRun(opts) // 正式逻辑
		},
	}
	cmd.Flags().StringVarP(&opts.Env, "env", "e", "prod", "target environment")
	return cmd
}

func deployRun(opts *DeployOptions) error {
	fmt.Printf("  deployRun: app=%s env=%s\n", opts.App, opts.Env)
	return nil
}

func s25_gh_three_piece() {
	header(25, "gh three-piece")
	// 正式执行
	root := &cobra.Command{Use: "ops", SilenceErrors: true, SilenceUsage: true}
	root.AddCommand(NewCmdDeploy(nil))
	root.SetArgs([]string{"deploy", "billing", "-e", "prod"})
	_ = root.Execute()

	// 测试模式：传 runF 捕获 opts，不打真实逻辑（gh 测试的精髓）
	var captured *DeployOptions
	testRoot := &cobra.Command{Use: "ops", SilenceErrors: true, SilenceUsage: true}
	testRoot.AddCommand(NewCmdDeploy(func(o *DeployOptions) error {
		captured = o
		return nil
	}))
	testRoot.SetArgs([]string{"deploy", "x", "-e", "dev"})
	_ = testRoot.Execute()
	fmt.Printf("  test captured opts: %+v\n", captured)
}
