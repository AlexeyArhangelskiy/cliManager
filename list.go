package cmd

import (
	"CLImanager/storage"
	"fmt"
	"github.com/spf13/cobra"
)

func NewListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Показать список задач",
		RunE: func(cmd *cobra.Command, args []string) error {
			tasks, err := storage.LoadTasks()
			if err != nil {
				return err
			}

			if len(tasks) == 0 {
				fmt.Println("Нет задач")
				return nil
			}

			fmt.Println("Список задач:")
			for _, t := range tasks {
				status := " "
				if t.Done {
					status = "✓"
				}
				fmt.Printf("[%d] %s %s\n", t.ID, status, t.Text)
			}
			return nil
		},
	}
}
