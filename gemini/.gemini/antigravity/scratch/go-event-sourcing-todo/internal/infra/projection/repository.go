package projection

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrTaskNotFoundInReadModel = errors.New("task not found in read model")
)

// Repository defines read queries and idempotent projection updates.
type Repository interface {
	Migrate(ctx context.Context) error
	GetByID(ctx context.Context, id string) (*TaskReadModel, error)
	ListAll(ctx context.Context) ([]*TaskReadModel, error)
	Insert(ctx context.Context, model *TaskReadModel) error
	UpdateDescription(ctx context.Context, id string, description string, version int, updatedAt time.Time) error
	UpdateStatus(ctx context.Context, id string, status string, version int, updatedAt time.Time) error
}

// SQLiteRepository implements the projection repository on SQLite.
type SQLiteRepository struct {
	db *sql.DB
}

// NewSQLiteRepository creates a new SQLite read model repository.
func NewSQLiteRepository(db *sql.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// Migrate ensures the projection table exists.
func (r *SQLiteRepository) Migrate(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS task_projections (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		status TEXT NOT NULL,
		version INTEGER NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_task_projections_status ON task_projections (status);
	`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

// GetByID finds a single task by ID from the projection.
func (r *SQLiteRepository) GetByID(ctx context.Context, id string) (*TaskReadModel, error) {
	query := `
	SELECT id, title, description, status, version, created_at, updated_at
	FROM task_projections
	WHERE id = ?
	`
	row := r.db.QueryRowContext(ctx, query, id)

	var m TaskReadModel
	var createdAtStr, updatedAtStr string
	err := row.Scan(&m.ID, &m.Title, &m.Description, &m.Status, &m.Version, &createdAtStr, &updatedAtStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTaskNotFoundInReadModel
		}
		return nil, fmt.Errorf("failed to query task projection: %w", err)
	}

	m.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAtStr)
	m.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAtStr)
	return &m, nil
}

// ListAll returns all tasks from the read model, sorted by creation date descending.
func (r *SQLiteRepository) ListAll(ctx context.Context) ([]*TaskReadModel, error) {
	query := `
	SELECT id, title, description, status, version, created_at, updated_at
	FROM task_projections
	ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query task list: %w", err)
	}
	defer rows.Close()

	var list []*TaskReadModel
	for rows.Next() {
		var m TaskReadModel
		var createdAtStr, updatedAtStr string
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.Status, &m.Version, &createdAtStr, &updatedAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan task row: %w", err)
		}
		m.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAtStr)
		m.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAtStr)
		list = append(list, &m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if list == nil {
		list = make([]*TaskReadModel, 0)
	}

	return list, nil
}

// Insert adds a newly created task into the projection.
func (r *SQLiteRepository) Insert(ctx context.Context, model *TaskReadModel) error {
	query := `
	INSERT INTO task_projections (id, title, description, status, version, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO NOTHING
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		model.ID,
		model.Title,
		model.Description,
		model.Status,
		model.Version,
		model.CreatedAt.Format(time.RFC3339Nano),
		model.UpdatedAt.Format(time.RFC3339Nano),
	)
	return err
}

// UpdateDescription updates description only if the incoming event version is newer.
func (r *SQLiteRepository) UpdateDescription(ctx context.Context, id string, description string, version int, updatedAt time.Time) error {
	query := `
	UPDATE task_projections
	SET description = ?, version = ?, updated_at = ?
	WHERE id = ? AND version < ?
	`
	_, err := r.db.ExecContext(ctx, query, description, version, updatedAt.Format(time.RFC3339Nano), id, version)
	return err
}

// UpdateStatus updates the task status only if the incoming event version is newer.
func (r *SQLiteRepository) UpdateStatus(ctx context.Context, id string, status string, version int, updatedAt time.Time) error {
	query := `
	UPDATE task_projections
	SET status = ?, version = ?, updated_at = ?
	WHERE id = ? AND version < ?
	`
	_, err := r.db.ExecContext(ctx, query, status, version, updatedAt.Format(time.RFC3339Nano), id, version)
	return err
}
