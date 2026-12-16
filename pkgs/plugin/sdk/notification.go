package sdk

import (
	"context"
	"errors"

	contracts "github.com/smtdfc/nagare/pkgs/plugin/contracts"
)

// NotificationRequest describes a user-facing notification sent through the
// host. Level accepts info, success, warning or error and defaults to info.
type NotificationRequest struct {
	Title     string
	Body      string
	Level     string
	Type      string
	SessionID string
}

func (p *PluginClient) Notify(ctx context.Context, request NotificationRequest) error {
	resp, err := sendAndWait[contracts.SendNotificationSuccessEventPayload, contracts.SendNotificationFailedEventPayload](
		ctx,
		p,
		contracts.SendNotificationEvent,
		contracts.SendNotificationEventPayload{
			Title:     request.Title,
			Body:      request.Body,
			Level:     request.Level,
			Type:      request.Type,
			SessionID: request.SessionID,
		},
		contracts.SendNotificationFailedEvent,
		contracts.SendNotificationSuccessEvent,
	)
	if err != nil {
		p.Logger.Error("failed to send notification", "error", err)
		return err
	}

	if !resp.IsSuccess {
		p.Logger.Error("failed to send notification", "error", resp.Error)
		return errors.New(resp.Error.Cause)
	}

	return nil
}
