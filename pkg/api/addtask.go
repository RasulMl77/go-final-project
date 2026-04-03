package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/RasulMl77/finalproject/pkg/db"
)

func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// 1. Десериализуем JSON из тела запроса в структуру db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, fmt.Sprintf("ошибка десериализации JSON: %v", err))
		return
	}

	// 2. Проверяем, что title не пустой
	if strings.TrimSpace(task.Title) == "" {
		writeError(w, "Не указан заголовок задачи")
		return
	}

	// 3. Проверяем и при необходимости корректируем дату
	if err := checkDate(&task); err != nil {
		writeError(w, err.Error())
		return
	}

	// 4. Добавляем задачу в базу
	id, err := db.AddTask(&task)
	if err != nil {
		writeError(w, fmt.Sprintf("Ошибка добавления задачи: %v", err))
		return
	}

	// 5. Возвращаем id добавленной задачи в JSON
	writeJson(w, map[string]string{
		"id": strconv.FormatInt(id, 10),
	})
}

func checkDate(task *db.Task) error {
	now := time.Now()

	// 1. Если дата пустая — ставим сегодняшнюю
	if task.Date == "" {
		task.Date = now.Format(dateLayout)
	}

	// 2. Парсим дату
	t, err := time.Parse(dateLayout, task.Date)
	if err != nil {
		return fmt.Errorf("некорректная дата: %v", err)
	}

	var next string

	// 3. Если есть repeat — проверяем и вычисляем следующую дату
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("некорректное правило repeat: %v", err)
		}
	}

	// 4. Проверяем, что дата не в прошлом
	if afterNow(now, t) {
		if task.Repeat == "" {
			task.Date = now.Format(dateLayout)
		} else {
			task.Date = next
		}
	}

	return nil
}
