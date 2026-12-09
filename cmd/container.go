/*
File: container.go
Author: YJ
Email: yj1516268@outlook.com
Created Time: 2024-06-30 16:06:45

Description: 执行子命令 'container'
*/

package cmd

import (
	"github.com/spf13/cobra"
	"github.com/yhyj/wocker/cli"
)

// containerCmd represents the container command
var containerCmd = &cobra.Command{
	Use:   "container",
	Short: "Manage docker containers",
	Long:  `Specify or interactively manage docker containers.`,
	Run: func(cmd *cobra.Command, args []string) {
		// 解析参数
		listFlag, _ := cmd.Flags().GetBool("list")

		if listFlag {
			cli.ListContainers()
		}
	},
}

func init() {
	containerCmd.Flags().Bool("list", false, "List all local containers")

	containerCmd.Flags().BoolP("help", "h", false, "help for container command")
	rootCmd.AddCommand(containerCmd)
}
