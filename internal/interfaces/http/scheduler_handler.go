package http

import (
	"context"
	stdhttp "net/http"

	echov4 "github.com/labstack/echo/v4"
	"message-sender/internal/domain"
)

type SchedulerHandler struct {
	Sched  domain.Scheduler
	AppCtx context.Context
	Repo   domain.MessageRepository
}

// @Summary Start scheduler
// @Produce json
// @Router  /start [post]
func (h *SchedulerHandler) Start(c echov4.Context) error {
	if h.Sched.IsRunning() {
		return c.JSON(stdhttp.StatusConflict, echov4.Map{
			"message": "already running",
		})
	}

	if err := h.Sched.Start(h.AppCtx); err != nil {
		return c.JSON(stdhttp.StatusInternalServerError, echov4.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(stdhttp.StatusOK, echov4.Map{
		"message": "started",
	})
}

// @Summary Stop scheduler
// @Produce json
// @Router  /stop [post]
func (h *SchedulerHandler) Stop(c echov4.Context) error {
	if err := h.Sched.Stop(context.Background()); err != nil {
		return c.JSON(stdhttp.StatusInternalServerError, echov4.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(stdhttp.StatusOK, echov4.Map{
		"message": "stopped",
	})
}

// @Summary Scheduler status
// @Produce json
// @Router  /status [get]
func (h *SchedulerHandler) Status(c echov4.Context) error {
	return c.JSON(stdhttp.StatusOK, echov4.Map{
		"running": h.Sched.IsRunning(),
	})
}

// @Summary Get sent messages
// @Description Retrieve a list of sent messages
// @Produce json
// @Success 200 {array} object "List of sent messages"
// @Router  /messages [get]
func (h *SchedulerHandler) GetSentMessages(c echov4.Context) error {
	msgs, err := h.Repo.GetSentMessages(h.AppCtx)
	if err != nil {
		return c.JSON(stdhttp.StatusInternalServerError, echov4.Map{
			"error": err.Error(),
		})
	}

	response := make([]echov4.Map, len(msgs))
	for i, msg := range msgs {
		response[i] = echov4.Map{
			"id":       msg.ID,
			"to":       msg.To,
			"content":  msg.Content,
			"status":   msg.Status,
			"sentAt":   msg.SentAt,
			"attempts": msg.Attempts,
		}
	}

	return c.JSON(stdhttp.StatusOK, response)
}
