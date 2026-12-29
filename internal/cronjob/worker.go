package cronjob

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	"github.com/nagare-agent/nagare/v2/internal/eventbus"
	"github.com/nagare-agent/nagare/v2/internal/notification"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

const defaultInterval = 15 * time.Second

type Worker struct {
	logger   *slog.Logger
	manager  *Manager
	eventBus *eventbus.EventBus
	notifier *notification.Manager
	interval time.Duration

	cancel context.CancelFunc
	done   chan struct{}
}

func (w *Worker) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.done = make(chan struct{})

	w.runOnce(ctx, time.Now())
	go w.loop(ctx)
}

func (w *Worker) Stop() {
	if w.cancel == nil {
		return
	}

	w.cancel()
	<-w.done
	w.cancel = nil
	w.done = nil
}

func (w *Worker) loop(ctx context.Context) {
	defer close(w.done)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			w.runOnce(ctx, now)
		}
	}
}

func (w *Worker) runOnce(ctx context.Context, now time.Time) {
	jobs, err := w.manager.Due(ctx, now)
	if err != nil {
		w.logger.Error("list due cronjobs failed", "err", err)
		return
	}

	for _, job := range jobs {
		if err := w.fire(ctx, job, now); err != nil {
			w.logger.Error("fire cronjob failed", "err", err, "cronjob_id", job.ID)
		}
	}
}

func (w *Worker) fire(ctx context.Context, job *domains.CronJob, now time.Time) error {
	err := w.eventBus.Publish(eventbus.SendConversationMessageEvent, eventbus.Payload{
		Data: eventbus.SendConversationMessage{
			InvokeID:  uuid.NewString(),
			SessionID: job.SessionID,
			Role:      eventbus.ConversationRoleUser,
			Message:   []message.Message{message.NewCronJobTriggerMessage(job.Prompt)},
		},
	})
	if err != nil {
		return err
	}

	if err := w.manager.Advance(ctx, job, now); err != nil {
		return err
	}

	w.notifier.Notify(ctx, &domains.Notification{
		Type:   "cronjob.triggered",
		Title:  "Cronjob ran",
		Body:   job.Name,
		Level:  domains.NotificationLevelInfo,
		Sender: "System",
	})

	return nil
}

// @Injectable
func NewCronJobWorker(logger *logger.Logger, manager *Manager, eventBus *eventbus.EventBus, notifier *notification.Manager) *Worker {
	return &Worker{
		logger:   logger.With("worker", "cronjob"),
		manager:  manager,
		eventBus: eventBus,
		notifier: notifier,
		interval: defaultInterval,
	}
}
