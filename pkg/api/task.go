package api

import (
	"net/http"

	"github.com/RasulMl77/finalproject/pkg/db"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r) // вернуть задачу по id
	case http.MethodPut:
		updateTaskHandler(w, r) // обновить задачу
	case http.MethodPost:
		addTaskHandler(w, r) // добавить задачу
	case http.MethodDelete:
		deleteTaskHandler(w, r) // удалить задачу
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}
type ErrorResp struct {
	Error string `json:"error"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")

	tasks, err := db.Tasks(50, search)
	if err != nil {
		writeJson(w, ErrorResp{Error: err.Error()})
		return
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
