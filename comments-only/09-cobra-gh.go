// 主题 9：cobra 命令框架 + gh 三件套  节 24-25  —— 背写版
package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

// ──────────────────────────────────────────────────────────────────────────────
// 24. cobra 命令框架
//   练习：root+deploy 子命令；StringVarP 绑 env；SetArgs 模拟参数；Execute。
// ──────────────────────────────────────────────────────────────────────────────
func s24_cobra() {
	header(24, "cobra")
	// TODO: var env string; root:=&cobra.Command{Use:"ops",SilenceErrors:true,SilenceUsage:true}
	// TODO: deploy:=&cobra.Command{Use:"deploy <app>",Args:cobra.ExactArgs(1),RunE:打印}
	// TODO: deploy.Flags().StringVarP(&env,"env","e","prod","...")
	// TODO: root.AddCommand(deploy); root.SetArgs([]string{"deploy","billing","-e","staging"}); root.Execute()
	fmt.Println("  [TODO] implement")
}

// ──────────────────────────────────────────────────────────────────────────────
// 25. gh 三件套（Options + NewCmdX(runF) + runX）
//   练习：DeployOptions；NewCmdDeploy 构造 cobra.Command，RunE 里填 opts.App、判 runF、否则 deployRun；
//        s25 里正式执行一次 + 测试模式（传 runF 捕获 opts）执行一次。
// ──────────────────────────────────────────────────────────────────────────────
type DeployOptions struct {
	App string
	Env string
}

func NewCmdDeploy(runF func(*DeployOptions) error) *cobra.Command {
	// TODO: opts:=&DeployOptions{}; cmd:=&cobra.Command{Use:"deploy <app>",Args:cobra.ExactArgs(1),
	//   RunE: func(c,args){ opts.App=args[0]; if runF!=nil {return runF(opts)}; return deployRun(opts) }}
	// TODO: cmd.Flags().StringVarP(&opts.Env,"env","e","prod","..."); return cmd
	return &cobra.Command{}
}

func deployRun(opts *DeployOptions) error {
	// TODO: fmt.Printf("  deployRun: app=%s env=%s\n", opts.App, opts.Env)
	return nil
}

func s25_gh_three_piece() {
	header(25, "gh three-piece")
	// TODO: 正式：root:=&cobra.Command{Use:"ops",SilenceErrors:true,SilenceUsage:true}; AddCommand(NewCmdDeploy(nil));
	//       SetArgs([]string{"deploy","billing","-e","prod"}); Execute()
	// TODO: 测试模式：var captured *DeployOptions; testRoot.AddCommand(NewCmdDeploy(func(o){captured=o;return nil}));
	//       SetArgs([]string{"deploy","x","-e","dev"}); Execute(); 打印 captured
	fmt.Println("  [TODO] implement")
}
