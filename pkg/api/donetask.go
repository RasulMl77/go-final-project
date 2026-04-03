package api

import (
	"net/http"
	"time"

	"github.com/RasulMl77/finalproject/pkg/db"
)

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{
			"error": "Не указан идентификатор",
		})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{
			"error": "Задача не найдена",
		})
		return
	}

	// Одноразовая задача: повторов нет → удаляем.
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJson(w, map[string]string{
				"error": err.Error(),
			})
			return
		}
		writeJson(w, map[string]string{})
		return
	}

	// Периодическая задача: пересчитываем дату следующего выполнения.
	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeJson(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	task.Date = next
	if err := db.UpdateTask(task); err != nil {
		writeJson(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJson(w, map[string]string{})
}

