package cmd

import (
	"CLImanager/storage"
	"fmt"
	"github.com/spf13/cobra"
	"strconv"
)

func NewRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm [ID]",
		Short: "Удалить задачу по ID",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("укажи ID задачи для удаления")
			}

			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("ID должен быть числом")
			}

			tasks, err := storage.LoadTasks()
			if err != nil {
				return err
			}

			index := -1
			var deletedTask storage.Task
			for i, t := range tasks {
				if t.ID == id {
					index = i
					deletedTask = t
					break
				}
			}

			if index == -1 {
				return fmt.Errorf("задача #%d не найдена", id)
			}

			tasks = append(tasks[:index], tasks[index+1:]...)

			if err := storage.SaveTasks(tasks); err != nil {
				return err
			}

			fmt.Printf("You have deleted the \"%s\" task.\n", deletedTask.Text)
			return nil
		},
	}
}
