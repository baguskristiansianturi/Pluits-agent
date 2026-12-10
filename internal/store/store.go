package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("task not found")

type Store struct { db *pgxpool.Pool }

type Task struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Kind string `json:"kind"`
	Status string `json:"status"`
	Payload json.RawMessage `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

func New(db *pgxpool.Pool) *Store { return &Store{db: db} }
func (s *Store) Ping(ctx context.Context) error { return s.db.Ping(ctx) }

func (s *Store) CreateTask(ctx context.Context, title, kind string, payload json.RawMessage) (Task, error) {
	var t Task
	err := s.db.QueryRow(ctx, `INSERT INTO agent_tasks(title,kind,payload) VALUES($1,$2,$3)
		RETURNING id::text,title,kind,status,payload,created_at`, title, kind, payload).
		Scan(&t.ID,&t.Title,&t.Kind,&t.Status,&t.Payload,&t.CreatedAt)
	return t, err
}

func (s *Store) ListTasks(ctx context.Context, limit int) ([]Task, error) {
	rows, err := s.db.Query(ctx, `SELECT id::text,title,kind,status,payload,created_at
		FROM agent_tasks ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	items := make([]Task,0)
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID,&t.Title,&t.Kind,&t.Status,&t.Payload,&t.CreatedAt); err != nil { return nil, err }
		items = append(items,t)
	}
	if err := rows.Err(); err != nil { return nil, err }
	return items,nil
}

func (s *Store) GetTask(ctx context.Context, id string) (Task,error) {
	var t Task
	err := s.db.QueryRow(ctx, `SELECT id::text,title,kind,status,payload,created_at FROM agent_tasks WHERE id=$1`, id).
		Scan(&t.ID,&t.Title,&t.Kind,&t.Status,&t.Payload,&t.CreatedAt)
	if errors.Is(err,pgx.ErrNoRows) { return Task{},ErrNotFound }
	return t,err
}
