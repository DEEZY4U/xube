package worker

import (
	"fmt"

	// "github.com/DEEZY4U/xube/task"

	"github.com/DEEZY4U/xube/internal/task"
	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
)

type Worker struct {
	Name      string
	Queue     queue.Queue
	Db        map[uuid.UUID]*task.Task
	TaskCount int
}

func (w *Worker) CollectStats() {
	fmt.Println("will collect stats")
}

func (w *Worker) RunTask() {
	fmt.Println("will start or stop task")
}

func (w *Worker) StartTask() {
	fmt.Println("will start a task")
}

func (w *Worker) StopTask() {
	fmt.Println("will stop a task")
}
