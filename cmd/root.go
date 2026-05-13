/*
Copyright © 2026 MARCO SOUZA <marco@tremtec.com>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/marco-souza/init/internal/initializers"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "init",
	Short: "A generic and opinionated project initializer for the applications I like to build",
	Run: func(cmd *cobra.Command, args []string) {
		yesToAll, err := cmd.Flags().GetBool("yes")
		if err != nil {
			panic(err)
		}

		initTools := []initializers.Initializer{
			{Name: "git", Command: "git init"},
			{Name: "mise", Command: "mise init"},
		}

		for _, tool := range initTools {
			if yesToAll {
				execTool(tool)
				continue
			}

			confirm, err := tool.Confirm()
			if err != nil {
				fmt.Printf("failed to init %s - %s\n", tool.Name, err)
				continue
			}

			if !confirm {
				fmt.Printf("skip %s init!\n", tool.Name)
				continue
			}

			execTool(tool)
		}

		fmt.Println("init completed! ✅")
	},
}

func execTool(tool initializers.Initializer) {
	err := tool.Execute()
	if err != nil {
		fmt.Printf("[%s] failed to init\n", tool.Name)
		panic(err)
	}
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("yes", "y", false, "Say 'yes' for all")

	// TODO: set log level to ERROR
}
