// 主题 9：cobra 命令框架 + gh 三件套  节 24-25  —— 背写版（真·只有注释）
package main

// ──────────────────────────────────────────────────────────────────────────────
// 24. cobra 命令框架
//   练习：var env string;
//        root:=&cobra.Command{Use:"ops",SilenceErrors:true,SilenceUsage:true};
//        deploy:=&cobra.Command{Use:"deploy <app>",Args:cobra.ExactArgs(1),
//          RunE:func(cmd,args){fmt.Printf("  deploy %s to %s\n", args[0], env); return nil}};
//        deploy.Flags().StringVarP(&env,"env","e","prod","...");
//        root.AddCommand(deploy); root.SetArgs([]string{"deploy","billing","-e","staging"}); root.Execute()。
//   提示：import "fmt" "github.com/spf13/cobra"。
// ──────────────────────────────────────────────────────────────────────────────
func s24_cobra() {
	// TODO: 实现本节。
}

// ──────────────────────────────────────────────────────────────────────────────
// 25. gh 三件套（Options + NewCmdX(runF) + runX）
//   练习（在此文件写声明）：
//     type DeployOptions struct { App string; Env string }
//     func NewCmdDeploy(runF func(*DeployOptions) error) *cobra.Command {
//       opts := &DeployOptions{}
//       cmd := &cobra.Command{Use:"deploy <app>", Args:cobra.ExactArgs(1),
//         RunE: func(c,args) error {
//           opts.App = args[0]
//           if runF != nil { return runF(opts) }    // 测试钩子
//           return deployRun(opts)
//         }}
//       cmd.Flags().StringVarP(&opts.Env,"env","e","prod","...")
//       return cmd
//     }
//     func deployRun(opts *DeployOptions) error { fmt.Printf("  deployRun: app=%s env=%s\n", opts.App, opts.Env); return nil }
//   s25 函数体：
//     正式：root:=&cobra.Command{Use:"ops",SilenceErrors:true,SilenceUsage:true}; AddCommand(NewCmdDeploy(nil));
//          SetArgs([]string{"deploy","billing","-e","prod"}); Execute()
//     测试模式：var captured *DeployOptions; testRoot.AddCommand(NewCmdDeploy(func(o){captured=o;return nil}));
//          SetArgs([]string{"deploy","x","-e","dev"}); Execute(); 打印 captured。
//   提示：import "fmt" "github.com/spf13/cobra"。
// ──────────────────────────────────────────────────────────────────────────────
func s25_gh_three_piece() {
	// TODO: 实现本节。
}
