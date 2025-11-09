package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"message-sender/internal/domain"
)

const defaultRepoTimeout = 5 * time.Second

type MessageRepository struct {
	db *sqlx.DB
}

func NewMessageRepository(db *sqlx.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) ClaimPending(parent context.Context, n int, worker string) ([]domain.Message, error) {
	if n <= 0 {
		return nil, errors.New("ClaimPending: n must be > 0")
	}

	opCtx, cancel := context.WithTimeout(parent, defaultRepoTimeout)
	defer cancel()

	tx, err := r.db.BeginTxx(opCtx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	query := `
WITH to_send AS (
    SELECT id, "to", content
    FROM messages
    WHERE status = $3
    ORDER BY id
    FOR UPDATE SKIP LOCKED
    LIMIT $1
)
UPDATE messages m
SET status   = $4,
    picked_at = NOW(),
    picked_by = $2
FROM to_send s
WHERE m.id = s.id
RETURNING m.id, m."to", m.content, m.status, m.picked_at, m.picked_by, m.sent_at, m.attempts;
`

	var messages []domain.Message
	if err := tx.SelectContext(opCtx, &messages, query, n, worker, domain.StatusPending, domain.StatusInProgress); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *MessageRepository) MarkSent(parent context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	opCtx, cancel := context.WithTimeout(parent, defaultRepoTimeout)
	defer cancel()

	_, err := r.db.ExecContext(opCtx, `
UPDATE messages
SET status=$2, sent_at=NOW()
WHERE id = ANY($1);
`, pq.Array(ids), domain.StatusSent)
	return err
}

func (r *MessageRepository) MarkFailed(parent context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	opCtx, cancel := context.WithTimeout(parent, defaultRepoTimeout)
	defer cancel()

	_, err := r.db.ExecContext(opCtx, `
UPDATE messages
SET status=$2, attempts=attempts+1
WHERE id = ANY($1);
`, pq.Array(ids), domain.StatusFailed)
	return err
}

func (r *MessageRepository) RequeueStale(parent context.Context, staleSeconds int) (int64, error) {
	opCtx, cancel := context.WithTimeout(parent, defaultRepoTimeout)
	defer cancel()

	res, err := r.db.ExecContext(opCtx, `
UPDATE messages
SET status=$2,
    picked_at=NULL,
    picked_by=NULL
WHERE status=$3
  AND picked_at < NOW() - ($1::int * INTERVAL '1 second');
`, staleSeconds, domain.StatusPending, domain.StatusInProgress)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *MessageRepository) GetSentMessages(parent context.Context) ([]domain.Message, error) {
	opCtx, cancel := context.WithTimeout(parent, defaultRepoTimeout)
	defer cancel()

	query := `
SELECT id, "to", content, status, picked_at, picked_by, sent_at, attempts
FROM messages
WHERE status = $1
ORDER BY sent_at DESC
`

	var messages []domain.Message
	if err := r.db.SelectContext(opCtx, &messages, query, domain.StatusSent); err != nil {
		return nil, err
	}

	return messages, nil
}
