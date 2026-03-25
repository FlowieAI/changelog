package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/FlowieAI/changelog/internal/models"
	"github.com/google/uuid"
)

// Repository defines the interface for changelog operations
type Repository interface {
	CreateChangelog(ctx context.Context, changelog *models.Changelog) error
	GetChangelog(ctx context.Context, id uuid.UUID) (*models.Changelog, error)
	ListChangelogs(ctx context.Context, limit, offset int) ([]*models.Changelog, error)
	UpdateChangelog(ctx context.Context, changelog *models.Changelog) error
	DeleteChangelog(ctx context.Context, id uuid.UUID) error
	MarkAsSeen(ctx context.Context, changelogID, userUUID uuid.UUID) error
	GetSeenBy(ctx context.Context, changelogID uuid.UUID) ([]*models.ChangelogSeen, error)
	CountChangelogs(ctx context.Context) (int, error)
}

// PostgresRepository implements Repository for PostgreSQL
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new PostgreSQL repository
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// CreateChangelog creates a new changelog
func (r *PostgresRepository) CreateChangelog(ctx context.Context, changelog *models.Changelog) error {
	query := `
		INSERT INTO changelogs (id, title, description, images, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query,
		changelog.ID,
		changelog.Title,
		changelog.Description,
		changelog.Images,
		changelog.CreatedAt,
		changelog.UpdatedAt,
	)
	return err
}

// GetChangelog retrieves a changelog by ID
func (r *PostgresRepository) GetChangelog(ctx context.Context, id uuid.UUID) (*models.Changelog, error) {
	query := `
		SELECT id, title, description, images, created_at, updated_at
		FROM changelogs
		WHERE id = $1
	`
	changelog := &models.Changelog{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&changelog.ID,
		&changelog.Title,
		&changelog.Description,
		&changelog.Images,
		&changelog.CreatedAt,
		&changelog.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("changelog not found")
	}
	return changelog, err
}

// ListChangelogs retrieves all changelogs with pagination
func (r *PostgresRepository) ListChangelogs(ctx context.Context, limit, offset int) ([]*models.Changelog, error) {
	query := `
		SELECT id, title, description, images, created_at, updated_at
		FROM changelogs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var changelogs []*models.Changelog
	for rows.Next() {
		changelog := &models.Changelog{}
		err := rows.Scan(
			&changelog.ID,
			&changelog.Title,
			&changelog.Description,
			&changelog.Images,
			&changelog.CreatedAt,
			&changelog.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		changelogs = append(changelogs, changelog)
	}
	return changelogs, rows.Err()
}

// UpdateChangelog updates an existing changelog
func (r *PostgresRepository) UpdateChangelog(ctx context.Context, changelog *models.Changelog) error {
	query := `
		UPDATE changelogs
		SET title = $1, description = $2, images = $3, updated_at = $4
		WHERE id = $5
	`
	result, err := r.db.ExecContext(ctx, query,
		changelog.Title,
		changelog.Description,
		changelog.Images,
		changelog.UpdatedAt,
		changelog.ID,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("changelog not found")
	}
	return nil
}

// DeleteChangelog deletes a changelog
func (r *PostgresRepository) DeleteChangelog(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM changelogs WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("changelog not found")
	}
	return nil
}

// MarkAsSeen marks a changelog as seen by a user
func (r *PostgresRepository) MarkAsSeen(ctx context.Context, changelogID, userUUID uuid.UUID) error {
	query := `
		INSERT INTO changelog_seen (changelog_id, user_uuid, seen_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (changelog_id, user_uuid) DO NOTHING
	`
	_, err := r.db.ExecContext(ctx, query, changelogID, userUUID)
	return err
}

// GetSeenBy retrieves all users who have seen a changelog
func (r *PostgresRepository) GetSeenBy(ctx context.Context, changelogID uuid.UUID) ([]*models.ChangelogSeen, error) {
	query := `
		SELECT changelog_id, user_uuid, seen_at
		FROM changelog_seen
		WHERE changelog_id = $1
		ORDER BY seen_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, changelogID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var seenRecords []*models.ChangelogSeen
	for rows.Next() {
		seen := &models.ChangelogSeen{}
		err := rows.Scan(
			&seen.ChangelogID,
			&seen.UserUUID,
			&seen.SeenAt,
		)
		if err != nil {
			return nil, err
		}
		seenRecords = append(seenRecords, seen)
	}
	return seenRecords, rows.Err()
}

// CountChangelogs returns the total number of changelogs
func (r *PostgresRepository) CountChangelogs(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM changelogs`
	var count int
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}
