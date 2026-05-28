package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TeguhA10/e-commerce-backend/internal/domain/notification/entity"
)

type TemplateRepository struct {
	DB *pgxpool.Pool
}

func NewTemplateRepository(
	db *pgxpool.Pool,
) *TemplateRepository {

	return &TemplateRepository{
		DB: db,
	}
}

func (r *TemplateRepository) FindByCode(
	code string,
) (*entity.NotificationTemplate, error) {

	query := `
	select
		id,
		code,
		name,
		channel,
		subject,
		body,
		is_active
	from notification_templates
	where code = $1
	and is_active = true
	limit 1
	`

	row := r.DB.QueryRow(
		context.Background(),
		query,
		code,
	)

	var template entity.NotificationTemplate

	err := row.Scan(
		&template.ID,
		&template.Code,
		&template.Name,
		&template.Channel,
		&template.Subject,
		&template.Body,
		&template.IsActive,
	)

	if err != nil {
		return nil, err
	}

	return &template, nil
}
