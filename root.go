package cmd

import (
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Task Command",
		Long:  "CLI для управления задачами (добавление, список, выполнение и т.д.)",
	}

	cmd.AddCommand(
		NewAddCmd(),
		NewListCmd(),
		NewDoCmd(),
		NewRmCmd(),
	)

	return cmd
}

func Execute() error {
	rootCmd := NewRootCmd()
	return rootCmd.Execute()
}
