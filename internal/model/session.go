package model

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Session struct {
	ID        string    `json:"id"`
	PlayerID  string    `json:"player_id"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type SessionStore struct {
	db *pgxpool.Pool
}

func NewSessionStore(db *pgxpool.Pool) *SessionStore {
	return &SessionStore{db: db}
}

func (s *SessionStore) Create(ctx context.Context, playerID, rawToken string, ttl time.Duration) (*Session, error) {
	hash := hashToken(rawToken)
	expiresAt := time.Now().Add(ttl)

	sess := &Session{}
	err := s.db.QueryRow(ctx, `
		INSERT INTO sessions (player_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, player_id, token_hash, expires_at, created_at
	`, playerID, hash, expiresAt).Scan(
		&sess.ID, &sess.PlayerID, &sess.TokenHash, &sess.ExpiresAt, &sess.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("session: create: %w", err)
	}
	return sess, nil
}

func (s *SessionStore) GetByToken(ctx context.Context, rawToken string) (*Session, error) {
	hash := hashToken(rawToken)
	sess := &Session{}
	err := s.db.QueryRow(ctx, `
		SELECT id, player_id, token_hash, expires_at, created_at
		FROM sessions
		WHERE token_hash = $1 AND expires_at > NOW()
	`, hash).Scan(
		&sess.ID, &sess.PlayerID, &sess.TokenHash, &sess.ExpiresAt, &sess.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("session: get by token: %w", err)
	}
	return sess, nil
}

func (s *SessionStore) Delete(ctx context.Context, rawToken string) error {
	hash := hashToken(rawToken)
	_, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hash)
	if err != nil {
		return fmt.Errorf("session: delete: %w", err)
	}
	return nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return fmt.Sprintf("%x", sum)
}
