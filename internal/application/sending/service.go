package sending

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"message-sender/internal/domain"
)

type Service struct {
	Repo               domain.MessageRepository
	Sender             domain.Sender
	IdempotencyChecker domain.IdempotencyChecker
	BatchSize          int
	Timeout            time.Duration
	WorkerID           string
}

func GenerateIdempotencyKey(message, to string) string {
	data := fmt.Sprintf("%s:%s", message, to)
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("msg:idempotency:%s", hex.EncodeToString(hash[:]))
}

func (s *Service) ProcessBatch(ctx context.Context) error {
	_, _ = s.Repo.RequeueStale(ctx, 600)

	msgs, err := s.Repo.ClaimPending(ctx, s.BatchSize, s.WorkerID)
	if err != nil {
		return err
	}
	if len(msgs) == 0 {
		return nil
	}

	var okIDs, failIDs []int64
	for _, m := range msgs {
		if s.IdempotencyChecker != nil {
			key := GenerateIdempotencyKey(m.Content, m.To)
			canSend, err := s.IdempotencyChecker.CheckAndSet(ctx, key)
			if err != nil {
				log.Printf("idempotency check failed id=%d: %v", m.ID, err)
				failIDs = append(failIDs, m.ID)
				continue
			}
			if !canSend {
				log.Printf("message already sent (idempotency) id=%d, to=%s", m.ID, m.To)
				okIDs = append(okIDs, m.ID)
				continue
			}
		}

		c, cancel := context.WithTimeout(ctx, s.Timeout)
		_, err := s.Sender.Send(c, m)
		cancel()
		if err != nil {
			log.Printf("send failed id=%d: %v", m.ID, err)
			failIDs = append(failIDs, m.ID)
			continue
		}
		okIDs = append(okIDs, m.ID)
	}

	if len(okIDs) > 0 {
		if err := s.Repo.MarkSent(ctx, okIDs); err != nil {
			return err
		}
	}
	if len(failIDs) > 0 {
		if err := s.Repo.MarkFailed(ctx, failIDs); err != nil {
			return err
		}
	}
	return nil
}
