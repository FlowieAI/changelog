package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Changelog represents a changelog post
type Changelog struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"` // HTML content
	Images      Images    `json:"images"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Images is a custom type for storing array of image URLs as JSONB
type Images []string

// Value implements the driver.Valuer interface for database insertion
func (i Images) Value() (driver.Value, error) {
	if i == nil {
		return json.Marshal([]string{})
	}
	return json.Marshal(i)
}

// Scan implements the sql.Scanner interface for database retrieval
func (i *Images) Scan(value interface{}) error {
	if value == nil {
		*i = []string{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to scan Images: not a byte slice")
	}

	return json.Unmarshal(bytes, i)
}

// ChangelogSeen represents a record of a user viewing a changelog
type ChangelogSeen struct {
	ChangelogID uuid.UUID `json:"changelog_id"`
	UserUUID    uuid.UUID `json:"user_uuid"`
	SeenAt      time.Time `json:"seen_at"`
}

// CreateChangelogRequest represents the request body for creating a changelog
type CreateChangelogRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Images      []string `json:"images"`
}

// UpdateChangelogRequest represents the request body for updating a changelog
type UpdateChangelogRequest struct {
	Title       *string  `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	Images      []string `json:"images,omitempty"`
}

// MarkSeenRequest represents the request body for marking a changelog as seen
type MarkSeenRequest struct {
	UserUUID string `json:"user_uuid"`
}

// Validate validates the CreateChangelogRequest
func (r *CreateChangelogRequest) Validate() error {
	if r.Title == "" {
		return errors.New("title is required")
	}
	if r.Description == "" {
		return errors.New("description is required")
	}
	return nil
}

// Validate validates the UpdateChangelogRequest
func (r *UpdateChangelogRequest) Validate() error {
	if r.Title != nil && *r.Title == "" {
		return errors.New("title cannot be empty")
	}
	if r.Description != nil && *r.Description == "" {
		return errors.New("description cannot be empty")
	}
	return nil
}

// Validate validates the MarkSeenRequest
func (r *MarkSeenRequest) Validate() error {
	if r.UserUUID == "" {
		return errors.New("user_uuid is required")
	}
	if _, err := uuid.Parse(r.UserUUID); err != nil {
		return errors.New("invalid user_uuid format")
	}
	return nil
}
