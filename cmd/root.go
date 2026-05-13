/*
Copyright © 2026 Marco Souza <souza.marco@proton.me>
*/
package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/marco-souza/init/internal/initializers"
	"github.com/marco-souza/init/internal/inquiry"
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

		iq := inquiry.New()

		iq.Push(&inquiry.ConfirmTool{Name: "git", YesToAll: yesToAll, Run: func() error {
			cmd := exec.Command("zsh", "-c", "git init")
			_, err := cmd.Output()
			return err
		}})

		iq.Push(&inquiry.ConfirmTool{Name: "mise", YesToAll: yesToAll, Run: func() error {
			// TODO: if find a mise.toml, ask if we should skip
			// TODO: set up mise with .env + tasks
			return err
		}})

		for {
			if iq.Done() {
				break
			}

			iq.ProcessNext()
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
