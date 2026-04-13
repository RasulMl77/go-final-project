package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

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

	if err := validateTaskForUpdate(&task); err != nil {
		writeJson(w, map[string]string{
			"error": err.Error(),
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

func validateTaskForUpdate(task *db.Task) error {
	if len(task.Date) != 8 {
		return fmt.Errorf("incorrect date")
	}
	if _, err := strconv.Atoi(task.Date); err != nil {
		return fmt.Errorf("incorrect date")
	}

	year, _ := strconv.Atoi(task.Date[0:4])
	month, _ := strconv.Atoi(task.Date[4:6])
	day, _ := strconv.Atoi(task.Date[6:8])
	if year < 2000 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 31 {
		return fmt.Errorf("incorrect date")
	}

	if strings.TrimSpace(task.Title) == "" {
		return fmt.Errorf("incorrect title")
	}

	repeat := strings.TrimSpace(task.Repeat)
	if repeat == "" {
		return nil
	}

	parts := strings.Fields(repeat)
	if len(parts) != 2 {
		return fmt.Errorf("incorrect repeat")
	}
	if parts[0] != "d" && parts[0] != "w" && parts[0] != "m" {
		return fmt.Errorf("incorrect repeat")
	}
	if _, err := strconv.Atoi(parts[1]); err != nil {
		return fmt.Errorf("incorrect repeat")
	}

	return nil
}
