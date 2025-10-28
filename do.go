package cmd

import (
	"CLImanager/storage"
	"fmt"
	"github.com/spf13/cobra"
	"strconv"
)

func NewDoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "do [ID]",
		Short: "Отметить задачу как выполненную",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("укажи ID задачи")
			}

			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("ID должен быть числом")
			}

			tasks, err := storage.LoadTasks()
			if err != nil {
				return err
			}

			found := false
			for i, t := range tasks {
				if t.ID == id {
					tasks[i].Done = true
					found = true
					break
				}
			}

			if !found {
				return fmt.Errorf("задача #%d не найдена", id)
			}

			if err := storage.SaveTasks(tasks); err != nil {
				return err
			}

			fmt.Printf("Задача #%d отмечена как выполненная!\n", id)
			return nil
		},
	}
}
