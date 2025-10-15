package rpc

import (
	"context"

	auc "nova/protos/auc/v1"
)

const (
	EVENT_TYPE_TOAST = "toastMsg"

	EVENT_STATUS_WARNING = "warning"
	EVENT_STATUS_SUCCESS = "success"
	EVENT_STATUS_ERROR   = "error"
	EVENT_STATUS_INFO    = "info"
)

type IEventMessageSender interface {
	ToastWarning(ctx context.Context, userName string, title, body, href string) error
	ToastInfo(ctx context.Context, userName string, title, body, href string) error
	ToastSuccess(ctx context.Context, userName string, title, body, href string) error
	ToastError(ctx context.Context, userName string, title, body, href string) error
}

type EventMessageSender struct {
	rpc IRpcClient
}

func NewEventMessageSender(rpc IRpcClient) IEventMessageSender {
	return &EventMessageSender{
		rpc: rpc,
	}
}

func (c *EventMessageSender) sendEventMessage(ctx context.Context, userName, title, body, href, status, eventType string) error {
	param := &auc.CreateEventMessageParams{
		ReceiverName: userName,
		Title:        title,
		Message: &auc.Message{
			Body: body,
			Href: href,
		},
		Status:    status,
		EventType: eventType,
	}
	client, err := c.rpc.EventMsgClient()
	if err != nil {
		return err
	}
	_, err = client.Create(ctx, param)
	return err
}

func (e *EventMessageSender) ToastWarning(ctx context.Context, userName string, title, body, href string) error {
	return e.sendEventMessage(ctx, userName, title, body, href, EVENT_STATUS_WARNING, EVENT_TYPE_TOAST)
}

func (e *EventMessageSender) ToastInfo(ctx context.Context, userName string, title, body, href string) error {
	return e.sendEventMessage(ctx, userName, title, body, href, EVENT_STATUS_INFO, EVENT_TYPE_TOAST)
}

func (e *EventMessageSender) ToastSuccess(ctx context.Context, userName string, title, body, href string) error {
	return e.sendEventMessage(ctx, userName, title, body, href, EVENT_STATUS_SUCCESS, EVENT_TYPE_TOAST)
}

func (e *EventMessageSender) ToastError(ctx context.Context, userName string, title, body, href string) error {
	return e.sendEventMessage(ctx, userName, title, body, href, EVENT_STATUS_ERROR, EVENT_TYPE_TOAST)
}
