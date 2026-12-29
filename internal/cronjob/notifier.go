package cronjob

import (
	"context"
	"log/slog"

	"github.com/nagare-agent/nagare/core/datastore/database/repositories"
	"github.com/nagare-agent/nagare/core/domains"
	"github.com/nagare-agent/nagare/core/eventbus"
	"github.com/nagare-agent/nagare/core/queues"
	"github.com/nagare-agent/nagare/pkgs/logger"
	"github.com/nagare-agent/nagare/pkgs/message"
)

type Notifier struct {
	logger      *slog.Logger
	messageRepo *repositories.MessageRepository
	queue       queues.ConversationMessageQueue
}

// NotifyCreated stores and streams a notice so the user sees the job that was
// just created. Failures are logged only: the job itself already exists.
func (n *Notifier) NotifyCreated(ctx context.Context, sessionID, invokeID string, job *domains.CronJob) {
	notice := message.NewCronJobCreatedMessage(job.Name, job.CronExpr, job.NextRunTime)
	notice.SetInvokeID(invokeID)

	if err := n.messageRepo.CreateBatch(ctx, sessionID, []message.Message{notice}); err != nil {
		n.logger.Error("persist cronjob notice failed", "err", err, "session_id", sessionID, "cronjob_id", job.ID)
	}

	if err := n.queue.Push(ctx, queues.ConversationMessageChunk{
		InvokeID:  invokeID,
		SessionID: sessionID,
		Role:      eventbus.ConversationRoleUser,
		Chunk:     notice,
	}); err != nil {
		n.logger.Error("stream cronjob notice failed", "err", err, "session_id", sessionID, "cronjob_id", job.ID)
	}
}

// @Injectable
func NewCronJobNotifier(log *logger.Logger, messageRepo *repositories.MessageRepository, conversationMessageQueue queues.ConversationMessageQueue) *Notifier {
	return &Notifier{
		logger:      log.With("module", "cronjob-notifier"),
		messageRepo: messageRepo,
		queue:       conversationMessageQueue,
	}
}
