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
		// TODO: init git
		git := initializers.Initializer{
			Name:    "git",
			Command: "git init",
		}

		confirm, err := git.Confirm()
		if err != nil {
			panic(err)
		}

		if !confirm {
			fmt.Printf("skip %s init!\n", git.Name)
			return
		}

		err = git.Execute()
		if err != nil {
			panic(err)
		}

		fmt.Println("init completed! ✅")
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// TODO: implement yes to all support
	rootCmd.Flags().BoolP("yes", "y", false, "Say 'yes' for all")

	// TODO: set log level to ERROR
}
