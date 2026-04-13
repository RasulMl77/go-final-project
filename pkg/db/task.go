package db

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	addTaskQuery = `
        INSERT INTO scheduler (date, title, comment, repeat)
        VALUES (?, ?, ?, ?)
    `
	tasksBaseQuery = `
            SELECT id, date, title, comment, repeat
            FROM scheduler
            ORDER BY date
            LIMIT ?
        `
	tasksByDateQuery = `
                SELECT id, date, title, comment, repeat
                FROM scheduler
                WHERE date = ?
                ORDER BY date
                LIMIT ?
            `
	tasksByLikeQuery = `
                SELECT id, date, title, comment, repeat
                FROM scheduler
                WHERE title LIKE ? OR comment LIKE ?
                ORDER BY date
                LIMIT ?
            `
	getTaskQuery = `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	WHERE id = ?
	`
	updateTaskQuery = `
		UPDATE scheduler
		SET date = ?, title = ?, comment = ?, repeat = ?
		WHERE id = ?
	`
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	res, err := DB.Exec(addTaskQuery, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

func Tasks(limit int, search string) ([]*Task, error) {
	rows, err := queryTasks(limit, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task

	for rows.Next() {
		var t Task
		var id int64

		if err := rows.Scan(&id, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}

		t.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, &t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}

func queryTasks(limit int, search string) (*sql.Rows, error) {
	search = strings.TrimSpace(search)
	if search == "" {
		return DB.Query(tasksBaseQuery, limit)
	}

	// пробуем как дату
	t, err := time.Parse("02.01.2006", search)
	if err == nil {
		dateStr := t.Format("20060102")
		return DB.Query(tasksByDateQuery, dateStr, limit)
	}

	// это текст → LIKE
	like := "%" + search + "%"
	return DB.Query(tasksByLikeQuery, like, like, limit)
}

func GetTask(id string) (*Task, error) {
	var t Task
	err := DB.QueryRow(getTaskQuery, id).Scan(
		&t.ID,
		&t.Date,
		&t.Title,
		&t.Comment,
		&t.Repeat,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, err
	}
	return &t, nil
}

func UpdateTask(task *Task) error {
	res, err := DB.Exec(updateTaskQuery,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
		task.ID,
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("incorrect id for updating task")
	}

	return nil
}

func DeleteTask(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("missing id")
	}
	if _, err := strconv.Atoi(id); err != nil {
		return fmt.Errorf("incorrect id")
	}

	res, err := DB.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}
