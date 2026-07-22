package repository

import (
	"database/sql"
	"task-tracker/models"
)

type TaskRepository struct {
	db *sql.DB
}

// Конструктор repository
func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// GetAll — получить все задачи
func (r *TaskRepository) GetAll() ([]models.Task, error) {
	rows, err := r.db.Query("SELECT id, title, done FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

// Create — создать новую задачу
func (r *TaskRepository) Create(title string) (*models.Task, error) {
	result, err := r.db.Exec("INSERT INTO tasks (title, done) VALUES (?, ?)", title, false)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.Task{
		ID:    int(id),
		Title: title,
		Done:  false,
	}, nil
}

// UpdateDone — обновить статус выполнения
func (r *TaskRepository) UpdateDone(id int, done bool) error {
	_, err := r.db.Exec("UPDATE tasks SET done = ? WHERE id = ?", done, id)
	return err
}

// Delete — удалить задачу по ID из базы данных
func (r *TaskRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	return err
}
