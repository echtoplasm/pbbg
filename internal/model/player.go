package model

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Player struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"-"`
}

type PlayerStore struct {
	db *pgxpool.Pool
}

func NewPlayerStore(db *pgxpool.Pool) *PlayerStore {
	return &PlayerStore{db: db}
}

func (s *PlayerStore) Create(ctx context.Context, username, passwordHash string) (*Player, error) {
	p := &Player{}
	err := s.db.QueryRow(ctx, `
		INSERT INTO players (username, password_hash)
		VALUES ($1, $2)
		RETURNING id, username, password_hash, created_at, updated_at
	`, username, passwordHash).Scan(
		&p.ID, &p.Username, &p.PasswordHash, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("player: create: %w", err)
	}
	return p, nil
}

func (s *PlayerStore) GetByUsername(ctx context.Context, username string) (*Player, error) {
	p := &Player{}
	err := s.db.QueryRow(ctx, `
		SELECT id, username, password_hash, created_at, updated_at
		FROM players
		WHERE username = $1 AND deleted_at IS NULL
	`, username).Scan(
		&p.ID, &p.Username, &p.PasswordHash, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("player: get by username: %w", err)
	}
	return p, nil
}

func (s *PlayerStore) GetByID(ctx context.Context, id string) (*Player, error) {
	p := &Player{}
	err := s.db.QueryRow(ctx, `
		SELECT id, username, password_hash, created_at, updated_at
		FROM players
		WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(
		&p.ID, &p.Username, &p.PasswordHash, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("player: get by id: %w", err)
	}
	return p, nil
}
