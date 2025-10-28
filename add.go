package cmd

import (
	"CLImanager/storage"
	"fmt"
	"github.com/spf13/cobra"
	"strings"
	"time"
)

func NewAddCmd() *cobra.Command {
	var expireStr string

	cmd := &cobra.Command{
		Use:   "add [text]",
		Short: "Добавить задачу",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return fmt.Errorf("укажи только текст задачи")
			}

			text := strings.Join(args, " ")

			var expiresIn time.Duration
			if expireStr != "" {
				var err error
				expiresIn, err = time.ParseDuration(expireStr)
				if err != nil {
					return fmt.Errorf("неверный формат времени: %v", err)
				}
			}

			tasks, err := storage.LoadTasks()
			if err != nil {
				return err
			}

			task := storage.NewTask(tasks, text, expiresIn)
			tasks = append(tasks, task)

			if err := storage.SaveTasks(tasks); err != nil {
				return err
			}

			fmt.Printf("Добавлена задача #%d: %s (время жизни: %v)\n", task.ID, task.Text, expiresIn)

			if expiresIn > 0 {
				go func(id int, ttl time.Duration) {
					time.Sleep(ttl)
					removeTaskByID(id)
				}(task.ID, expiresIn)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&expireStr, "expire", "e", "", "через сколько удалить задачу (например: 10s, 5m, 1h)")
	return cmd
}

func removeTaskByID(id int) {
	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Printf("ошибка загрузки задач: %v\n", err)
		return
	}

	index := -1
	for i, t := range tasks {
		if t.ID == id {
			index = i
			break
		}
	}
	if index == -1 {
		return
	}

	tasks = append(tasks[:index], tasks[index+1:]...)
	_ = storage.SaveTasks(tasks)
	fmt.Printf("Задача #%d время истекло.\n", id)
}
