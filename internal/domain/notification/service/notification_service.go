package service

import (
	"github.com/google/uuid"

	notificationEntity "github.com/TeguhA10/e-commerce-backend/internal/domain/notification/entity"
	"github.com/TeguhA10/e-commerce-backend/internal/domain/notification/provider/email"
	"github.com/TeguhA10/e-commerce-backend/internal/domain/notification/renderer"
	"github.com/TeguhA10/e-commerce-backend/internal/domain/notification/repository"
)

type NotificationService struct {
	NotificationRepo *repository.NotificationRepository
	TemplateRepo     *repository.TemplateRepository

	Renderer *renderer.TemplateRenderer

	EmailProvider email.Provider
}

func NewNotificationService(
	notificationRepo *repository.NotificationRepository,
	templateRepo *repository.TemplateRepository,
	renderer *renderer.TemplateRenderer,
	emailProvider email.Provider,
) *NotificationService {

	return &NotificationService{
		NotificationRepo: notificationRepo,
		TemplateRepo:     templateRepo,
		Renderer:         renderer,
		EmailProvider:    emailProvider,
	}
}

func (s *NotificationService) SendEmailTemplate(
	userID *string,
	to string,
	templateCode string,
	data map[string]interface{},
) error {

	// =====================================
	// FIND TEMPLATE
	// =====================================

	template, err := s.TemplateRepo.FindByCode(
		templateCode,
	)

	if err != nil {
		return err
	}

	// =====================================
	// RENDER BODY
	// =====================================

	renderedBody, err := s.Renderer.Render(
		template.Body,
		data,
	)

	if err != nil {
		return err
	}

	subject := ""

	if template.Subject != nil {
		subject = *template.Subject
	}

	// =====================================
	// CREATE NOTIFICATION
	// =====================================

	notificationID := uuid.NewString()

	notification := &notificationEntity.Notification{
		ID:         notificationID,
		UserID:     userID,
		TemplateID: &template.ID,

		Channel: template.Channel,

		Title: subject,
		Body:  renderedBody,
	}

	err = s.NotificationRepo.CreateNotification(
		notification,
	)

	if err != nil {
		return err
	}

	// =====================================
	// CREATE DELIVERY
	// =====================================

	delivery := &notificationEntity.NotificationDelivery{
		ID: uuid.NewString(),

		NotificationID: notificationID,

		Channel:   template.Channel,
		Recipient: to,

		Status: "pending",
	}

	err = s.NotificationRepo.CreateDelivery(
		delivery,
	)

	if err != nil {
		return err
	}

	// =====================================
	// SEND EMAIL
	// =====================================

	err = s.EmailProvider.Send(
		to,
		subject,
		renderedBody,
	)

	if err != nil {
		return err
	}

	return nil
}
