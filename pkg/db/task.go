package db

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	const query = `
        INSERT INTO scheduler (date, title, comment, repeat)
        VALUES (?, ?, ?, ?)
    `

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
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
	var rows *sql.Rows
	var err error

	if strings.TrimSpace(search) == "" {
		const baseQuery = `
            SELECT id, date, title, comment, repeat
            FROM scheduler
            ORDER BY date
            LIMIT ?
        `
		rows, err = DB.Query(baseQuery, limit)
		if err != nil {
			return nil, err
		}
	} else {
		// пробуем как дату
		t, parseErr := time.Parse("02.01.2006", search)
		if parseErr == nil {
			// это дата
			dateStr := t.Format("20060102")

			const dateQuery = `
                SELECT id, date, title, comment, repeat
                FROM scheduler
                WHERE date = ?
                ORDER BY date
                LIMIT ?
            `
			rows, err = DB.Query(dateQuery, dateStr, limit)
			if err != nil {
				return nil, err
			}
		} else {
			// это текст → LIKE
			like := "%" + search + "%"

			const likeQuery = `
                SELECT id, date, title, comment, repeat
                FROM scheduler
                WHERE title LIKE ? OR comment LIKE ?
                ORDER BY date
                LIMIT ?
            `
			rows, err = DB.Query(likeQuery, like, like, limit)
			if err != nil {
				return nil, err
			}
		}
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

func GetTask(id string) (*Task, error) {
	query := `
	SELECT id, date, title, comment, repeat
	FROM scheduler
	WHERE id = ?
	`
	var t Task
	err := DB.QueryRow(query, id).Scan(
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

	if strings.TrimSpace(task.Repeat) != "" {
		parts := strings.Fields(task.Repeat)
		if len(parts) != 2 {
			return fmt.Errorf("incorrect repeat")
		}
		if parts[0] != "d" && parts[0] != "w" && parts[0] != "m" {
			return fmt.Errorf("incorrect repeat")
		}
		if _, err := strconv.Atoi(parts[1]); err != nil {
			return fmt.Errorf("incorrect repeat")
		}
	}

	query := `
		UPDATE scheduler
		SET date = ?, title = ?, comment = ?, repeat = ?
		WHERE id = ?
	`
	res, err := DB.Exec(query,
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
