package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cssd-evacuate",
	Short: "CSSD-Evacuate — 消毒包紧急调渡路线规划器",
	Long:  `将临时取消手术后的消毒包紧急再调度建模为约束满足问题，输出应急调渡路线图。`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("CSSD-Evacuate CLI")
		fmt.Println("使用 evacuate 命令进行紧急调渡")
	},
}

var evacuateCmd = &cobra.Command{
	Use:   "evacuate <package_id> <operation_id>",
	Short: "紧急调渡消毒包",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		packageID := args[0]
		operationID := args[1]
		fmt.Printf("紧急调渡请求已接收\n")
		fmt.Printf("消毒包ID: %s\n", packageID)
		fmt.Printf("原手术ID: %s\n", operationID)
		fmt.Println("请通过 API 服务器处理...")
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "查询当前状态",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("系统状态: 就绪")
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("CSSD-Evacuate v0.1.0")
	},
}

func init() {
	rootCmd.AddCommand(evacuateCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}