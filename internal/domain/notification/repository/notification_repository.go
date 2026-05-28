package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TeguhA10/e-commerce-backend/internal/domain/notification/entity"
)

type NotificationRepository struct {
	DB *pgxpool.Pool
}

func NewNotificationRepository(
	db *pgxpool.Pool,
) *NotificationRepository {

	return &NotificationRepository{
		DB: db,
	}
}

func (r *NotificationRepository) CreateNotification(
	notification *entity.Notification,
) error {

	query := `
	insert into notifications (
		id,
		user_id,
		template_id,
		channel,
		title,
		body
	)
	values (
		$1,
		$2,
		$3,
		$4,
		$5,
		$6
	)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		notification.ID,
		notification.UserID,
		notification.TemplateID,
		notification.Channel,
		notification.Title,
		notification.Body,
	)

	return err
}

func (r *NotificationRepository) CreateDelivery(
	delivery *entity.NotificationDelivery,
) error {

	query := `
	insert into notification_deliveries (
		id,
		notification_id,
		channel,
		recipient,
		status
	)
	values (
		$1,
		$2,
		$3,
		$4,
		$5
	)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		delivery.ID,
		delivery.NotificationID,
		delivery.Channel,
		delivery.Recipient,
		delivery.Status,
	)

	return err
}
