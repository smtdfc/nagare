package message

import (
	"time"

	"github.com/google/uuid"
)

const (
	CronJobTrigger MessageType = "CronJobTrigger"
	CronJobCreated MessageType = "CronJobCreated"
)

type CronJobTriggerMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	CreatedAt time.Time   `json:"created_at"`
	Type      MessageType `json:"type" go2ts:"value='CronJobTrigger'"`
	Prompt    string      `json:"prompt"`
}

func (c *CronJobTriggerMessage) GetID() string {
	return c.ID
}

func (c *CronJobTriggerMessage) GetCreatedAt() time.Time {
	return c.CreatedAt
}

func (c *CronJobTriggerMessage) GetInvokeID() string {
	return c.InvokeID
}

func (c *CronJobTriggerMessage) GetType() MessageType {
	return c.Type
}

func (c *CronJobTriggerMessage) SetInvokeID(id string) {
	c.InvokeID = id
}

func NewCronJobTriggerMessage(prompt string) *CronJobTriggerMessage {
	return &CronJobTriggerMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		CreatedAt: time.Now(),
		Type:      CronJobTrigger,
		Prompt:    prompt,
	}
}

type CronJobCreatedMessage struct {
	ID          string      `json:"id"`
	InvokeID    string      `json:"invoke_id"`
	CreatedAt   time.Time   `json:"created_at"`
	Type        MessageType `json:"type" go2ts:"value='CronJobCreated'"`
	Name        string      `json:"name"`
	CronExpr    string      `json:"cron_expr"`
	NextRunTime *time.Time  `json:"next_run_time"`
}

func (c *CronJobCreatedMessage) GetID() string {
	return c.ID
}

func (c *CronJobCreatedMessage) GetCreatedAt() time.Time {
	return c.CreatedAt
}

func (c *CronJobCreatedMessage) GetInvokeID() string {
	return c.InvokeID
}

func (c *CronJobCreatedMessage) GetType() MessageType {
	return c.Type
}

func (c *CronJobCreatedMessage) SetInvokeID(id string) {
	c.InvokeID = id
}

func NewCronJobCreatedMessage(name, cronExpr string, nextRunTime *time.Time) *CronJobCreatedMessage {
	return &CronJobCreatedMessage{
		ID:          uuid.New().String(),
		InvokeID:    "",
		CreatedAt:   time.Now(),
		Type:        CronJobCreated,
		Name:        name,
		CronExpr:    cronExpr,
		NextRunTime: nextRunTime,
	}
}
