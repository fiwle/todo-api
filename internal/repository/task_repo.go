package repository

import (
    "database/sql"
    "github.com/fiwle/todo-api/internal/models"
    "time"
)

type TaskRepository struct {
    db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
    return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(task *models.Task) error {
    query := `INSERT INTO tasks (title, description, done) VALUES (?, ?, ?)`
    result, err := r.db.Exec(query, task.Title, task.Description, task.Done)
    if err != nil {
        return err
    }
    id, err := result.LastInsertId()
    if err != nil {
        return err
    }
    task.ID = id
    return nil
}

func (r *TaskRepository) GetAll() ([]models.Task, error) {
    rows, err := r.db.Query(`SELECT id, title, description, done, created_at, updated_at FROM tasks ORDER BY created_at DESC`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var tasks []models.Task
    for rows.Next() {
        var t models.Task
        err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt, &t.UpdatedAt)
        if err != nil {
            return nil, err
        }
        tasks = append(tasks, t)
    }
    return tasks, nil
}

func (r *TaskRepository) GetByID(id int64) (*models.Task, error) {
    var t models.Task
    query := `SELECT id, title, description, done, created_at, updated_at FROM tasks WHERE id = ?`
    err := r.db.QueryRow(query, id).Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt, &t.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return &t, nil
}

func (r *TaskRepository) Update(task *models.Task) error {
    query := `UPDATE tasks SET title = ?, description = ?, done = ?, updated_at = ? WHERE id = ?`
    _, err := r.db.Exec(query, task.Title, task.Description, task.Done, time.Now(), task.ID)
    return err
}

func (r *TaskRepository) Delete(id int64) error {
    _, err := r.db.Exec(`DELETE FROM tasks WHERE id = ?`, id)
    return err
}