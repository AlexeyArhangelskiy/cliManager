package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const fileName = "tasks.json"

type Task struct {
	ID        int           `json:"id"`
	Text      string        `json:"text"`
	Done      bool          `json:"done"`
	ExpiresIn time.Duration `json:"expires_in"`
	CreatedAt time.Time     `json:"created_at"`
}

func NewTask(tasks []Task, text string, expiresIn time.Duration) Task {
	return Task{
		ID:        NextID(tasks),
		Text:      text,
		Done:      false,
		ExpiresIn: expiresIn,
		CreatedAt: time.Now(),
	}
}

func LoadTasks() ([]Task, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	tasks, changed := removeExpiredTasks(tasks)
	if changed {
		_ = SaveTasks(tasks)
	}

	return tasks, nil
}

func SaveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	tmp := fileName + ".tmp"
	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return err
	}

	return os.Rename(tmp, fileName)
}

func NextID(tasks []Task) int {
	max := 0
	for _, task := range tasks {
		if task.ID > max {
			max = task.ID
		}
	}
	return max + 1
}

func removeExpiredTasks(tasks []Task) ([]Task, bool) {
	now := time.Now()
	changed := false
	var active []Task
	for _, t := range tasks {
		if t.ExpiresIn > 0 && now.Sub(t.CreatedAt) > t.ExpiresIn {
			fmt.Printf("Задача #%d (%s) истекла и удалена.\n", t.ID, t.Text)
			changed = true
			continue
		}
		active = append(active, t)
	}
	return active, changed
}
