package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use: "template",
}

func init() {
	rootCmd.AddCommand(RunService())
	rootCmd.AddCommand(Migrate())
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}
