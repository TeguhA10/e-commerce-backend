package entity

type NotificationTemplate struct {
	ID string

	Code string
	Name string

	Channel string

	Subject *string
	Body    string

	IsActive bool
}
