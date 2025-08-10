package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"github.com/example/helios/internal/models"
)

var ErrNotFound = errors.New("not found")

type DB struct{ *sql.DB }

func Open(dsn string) (*DB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil { return nil, err }
	if err := migrate(db); err != nil { return nil, err }
	return &DB{db}, nil
}

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS tasks(
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			done INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		);
	`)
	return err
}

func (db *DB) ListTasks(ctx context.Context) ([]models.Task, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, title, done, created_at, updated_at FROM tasks ORDER BY created_at DESC")
	if err != nil { return nil, err }
	defer rows.Close()
	var out []models.Task
	for rows.Next() {
		var t models.Task
		var done int
		if err := rows.Scan(&t.ID, &t.Title, &done, &t.CreatedAt, &t.UpdatedAt); err != nil { return nil, err }
		t.Done = done == 1
		out = append(out, t)
	}
	return out, rows.Err()
}

func (db *DB) CreateTask(ctx context.Context, nt models.NewTask) (models.Task, error) {
	id := uuid.NewString()
	now := time.Now().UTC()
	_, err := db.ExecContext(ctx, "INSERT INTO tasks(id, title, done, created_at, updated_at) VALUES(?,?,?,?,?)",
		id, nt.Title, 0, now, now)
	if err != nil { return models.Task{}, err }
	return models.Task{ID: id, Title: nt.Title, Done: false, CreatedAt: now, UpdatedAt: now}, nil
}

func (db *DB) GetTask(ctx context.Context, id string) (models.Task, error) {
	row := db.QueryRowContext(ctx, "SELECT id, title, done, created_at, updated_at FROM tasks WHERE id=?", id)
	var t models.Task
	var done int
	if err := row.Scan(&t.ID, &t.Title, &done, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return models.Task{}, ErrNotFound }
		return models.Task{}, err
	}
	t.Done = done == 1
	return t, nil
}

func (db *DB) UpdateTask(ctx context.Context, id string, ut models.UpdateTask) (models.Task, error) {
	cur, err := db.GetTask(ctx, id)
	if err != nil { return models.Task{}, err }
	if ut.Title != nil { cur.Title = *ut.Title }
	if ut.Done != nil { cur.Done = *ut.Done }
	cur.UpdatedAt = time.Now().UTC()
	_, err = db.ExecContext(ctx, "UPDATE tasks SET title=?, done=?, updated_at=? WHERE id=?",
		cur.Title, boolToInt(cur.Done), cur.UpdatedAt, id)
	if err != nil { return models.Task{}, err }
	return cur, nil
}

func (db *DB) DeleteTask(ctx context.Context, id string) error {
	res, err := db.ExecContext(ctx, "DELETE FROM tasks WHERE id=?", id)
	if err != nil { return err }
	n, _ := res.RowsAffected()
	if n == 0 { return ErrNotFound }
	return nil
}

func boolToInt(b bool) int { if b { return 1 }; return 0 }
