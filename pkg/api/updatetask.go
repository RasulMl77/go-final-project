package api

import (
	"encoding/json"
	"net/http"

	"github.com/RasulMl77/finalproject/pkg/db"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Создаём структуру, куда распарсим JSON из тела запроса
	var task db.Task

	// 2. Пробуем прочитать JSON
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, map[string]string{
			"error": "Некорректный JSON",
		})
		return
	}

	// 3. Проверяем, что ID передан
	if task.ID == "" {
		writeJson(w, map[string]string{
			"error": "Не указан идентификатор",
		})
		return
	}

	// 4. Пытаемся обновить задачу в базе
	err = db.UpdateTask(&task)
	if err != nil {
		writeJson(w, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// 5. Всё хорошо — возвращаем пустой JSON
	writeJson(w, map[string]string{})
}
