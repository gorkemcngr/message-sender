package domain

import (
	"context"
	"time"
)

type MessageStatus string

const (
	StatusPending    MessageStatus = "pending"
	StatusInProgress MessageStatus = "in_progress"
	StatusSent       MessageStatus = "sent"
	StatusFailed     MessageStatus = "failed"
)

type Message struct {
	ID       int64         `db:"id"`
	To       string        `db:"to"`
	Content  string        `db:"content"`
	Status   MessageStatus `db:"status"`
	PickedAt *time.Time    `db:"picked_at"`
	PickedBy *string       `db:"picked_by"`
	SentAt   *time.Time    `db:"sent_at"`
	Attempts int           `db:"attempts"`
}

type MessageRepository interface {
	ClaimPending(ctx context.Context, n int, worker string) ([]Message, error)
	MarkSent(ctx context.Context, ids []int64) error
	MarkFailed(ctx context.Context, ids []int64) error
	RequeueStale(ctx context.Context, staleSeconds int) (int64, error)
	GetSentMessages(ctx context.Context) ([]Message, error)
}

type Sender interface {
	Send(ctx context.Context, msg Message) (messageID string, err error)
}

type Scheduler interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	IsRunning() bool
}

type IdempotencyChecker interface {
	CheckAndSet(ctx context.Context, key string) (bool, error)
}
