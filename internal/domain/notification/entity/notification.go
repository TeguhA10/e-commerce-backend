package entity

import "time"

type Notification struct {
	ID         string
	UserID     *string
	TemplateID *string

	Channel string

	Title string
	Body  string

	Data map[string]interface{}

	IsRead bool

	ReadAt *time.Time
	SentAt *time.Time

	CreatedAt time.Time
}
