package service

import (
	"errors"

	"github.com/google/uuid"

	authEntity "github.com/TeguhA10/e-commerce-backend/internal/domain/auth/entity"
	"github.com/TeguhA10/e-commerce-backend/internal/domain/auth/repository"
	"github.com/TeguhA10/e-commerce-backend/internal/domain/auth/utils"
	"github.com/TeguhA10/e-commerce-backend/internal/domain/notification/service"
	"github.com/TeguhA10/e-commerce-backend/internal/domain/user/entity"
)

type AuthService struct {
	Repo    *repository.AuthRepository
	OTPRepo *repository.OTPRepository

	notificationService *service.NotificationService
	AccessSecret        string
	RefreshSecret       string
	GoogleClientID      string
}

func NewAuthService(
	repo *repository.AuthRepository,
	otpRepo *repository.OTPRepository,
	notificationService *service.NotificationService,
	accessSecret string,
	refreshSecret string,
	googleClientID string,
) *AuthService {

	return &AuthService{
		Repo:                repo,
		OTPRepo:             otpRepo,
		notificationService: notificationService,
		AccessSecret:        accessSecret,
		RefreshSecret:       refreshSecret,
		GoogleClientID:      googleClientID,
	}
}

func (s *AuthService) GoogleLogin(
	googleToken string,
	userAgent string,
	ipAddress string,
) (*authEntity.AuthTokens, error) {

	googleUser, err := utils.VerifyGoogleToken(
		googleToken,
		s.GoogleClientID,
	)

	if err != nil {
		return nil, err
	}

	user, _ := s.Repo.FindSocialAccount(
		"google",
		googleUser.GoogleID,
	)

	if user == nil {

		userID := uuid.NewString()

		newUser := &entity.User{
			ID:    userID,
			Name:  googleUser.Name,
			Email: googleUser.Email,
		}

		err = s.Repo.CreateUser(newUser)

		if err != nil {
			return nil, err
		}

		err = s.Repo.CreateSocialAccount(
			userID,
			"google",
			googleUser.GoogleID,
			googleUser.Email,
		)

		if err != nil {
			return nil, err
		}

		user = newUser
	}

	accessToken, _ := utils.GenerateAccessToken(
		user.ID,
		s.AccessSecret,
	)

	refreshToken, _ := utils.GenerateRefreshToken(
		user.ID,
		s.RefreshSecret,
	)

	refreshHash := utils.HashToken(
		refreshToken,
	)

	err = s.Repo.CreateSession(
		user.ID,
		refreshHash,
		userAgent,
		ipAddress,
	)

	if err != nil {
		return nil, err
	}

	return &authEntity.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) Register(
	name string,
	email string,
	password string,
	userAgent string,
	ipAddress string,
) (*authEntity.AuthTokens, error) {

	// =========================
	// CHECK EXISTING USER
	// =========================

	existingUser, err := s.Repo.FindUserByEmail(email)

	if err != nil {
		return nil, err
	}

	if existingUser != nil {
		return nil, errors.New("email already used")
	}

	// =========================
	// PREPARE DATA
	// =========================

	userID := uuid.NewString()

	passwordHash := utils.HashPassword(password)

	user := &entity.User{
		ID:    userID,
		Name:  name,
		Email: email,
	}

	// =========================
	// CREATE USER
	// =========================

	err = s.Repo.CreateUser(user)

	if err != nil {
		return nil, err
	}

	// =========================
	// CREATE CREDENTIAL
	// =========================

	err = s.Repo.CreateCredential(
		userID,
		passwordHash,
	)

	if err != nil {
		return nil, err
	}

	// =========================
	// GENERATE OTP
	// =========================

	otp := utils.GenerateOTP()

	err = s.OTPRepo.CreateOTP(
		email,
		otp,
		"email_verification",
	)

	if err != nil {
		return nil, err
	}

	// =========================
	// SEND EMAIL
	// =========================

	err = s.notificationService.SendEmailTemplate(
		nil,
		email,
		"EMAIL_VERIFY_OTP",
		map[string]interface{}{
			"name": name,
			"otp":  otp,
		},
	)

	if err != nil {
		return nil, err
	}

	// =========================
	// GENERATE TOKENS
	// =========================

	accessToken, err := utils.GenerateAccessToken(
		userID,
		s.AccessSecret,
	)

	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateRefreshToken(
		userID,
		s.RefreshSecret,
	)

	if err != nil {
		return nil, err
	}

	// =========================
	// CREATE SESSION
	// =========================

	refreshTokenHash := utils.HashToken(refreshToken)

	err = s.Repo.CreateSession(
		userID,
		refreshTokenHash,
		userAgent,
		ipAddress,
	)

	if err != nil {
		return nil, err
	}

	// =========================
	// RESPONSE
	// =========================

	return &authEntity.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) Login(
	email string,
	password string,
	userAgent string,
	ipAddress string,
) (*authEntity.AuthTokens, error) {

	user, err := s.Repo.FindUserCredentialByEmail(email)

	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	valid := utils.VerifyPassword(
		password,
		user.Password,
	)

	if !valid {
		return nil, errors.New("invalid credentials")
	}

	accessToken, _ := utils.GenerateAccessToken(
		user.ID,
		s.AccessSecret,
	)

	refreshToken, _ := utils.GenerateRefreshToken(
		user.ID,
		s.RefreshSecret,
	)

	refreshHash := utils.HashToken(
		refreshToken,
	)

	err = s.Repo.CreateSession(
		user.ID,
		refreshHash,
		userAgent,
		ipAddress,
	)

	if err != nil {
		return nil, err
	}

	return &authEntity.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) RefreshToken(
	refreshToken string,
) (*authEntity.AuthTokens, error) {

	hash := utils.HashToken(refreshToken)

	userID, err := s.Repo.FindSessionByRefreshHash(hash)

	if err != nil {
		return nil, errors.New("invalid session")
	}

	err = s.Repo.RevokeSession(
		hash,
		"rotated",
	)

	if err != nil {
		return nil, err
	}

	accessToken, _ := utils.GenerateAccessToken(
		userID,
		s.AccessSecret,
	)

	newRefresh, _ := utils.GenerateRefreshToken(
		userID,
		s.RefreshSecret,
	)

	newHash := utils.HashToken(newRefresh)

	err = s.Repo.CreateSession(
		userID,
		newHash,
		"",
		"",
	)

	if err != nil {
		return nil, err
	}

	return &authEntity.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: newRefresh,
	}, nil
}

func (s *AuthService) VerifyEmail(
	email string,
	code string,
) error {

	err := s.OTPRepo.VerifyOTP(
		email,
		code,
		"email_verification",
	)

	if err != nil {
		return err
	}

	return s.Repo.MarkEmailVerified(email)
}

func (s *AuthService) RequestPasswordReset(
	email string,
) error {

	user, err := s.Repo.FindUserByEmail(email)

	if err != nil {
		return err
	}

	otp := utils.GenerateOTP()

	err = s.OTPRepo.CreateOTP(
		email,
		otp,
		"reset_password",
	)

	if err != nil {
		return err
	}

	err = s.notificationService.SendEmailTemplate(
		nil,
		user.Email,
		"EMAIL_VERIFY_OTP",
		map[string]interface{}{
			"name": user.Name,
			"otp":  otp,
		},
	)

	return err
}

func (s *AuthService) ResetPassword(
	email string,
	code string,
	newPassword string,
) error {

	err := s.OTPRepo.VerifyOTP(
		email,
		code,
		"reset_password",
	)

	if err != nil {
		return err
	}

	passwordHash := utils.HashPassword(
		newPassword,
	)

	err = s.Repo.UpdatePassword(
		email,
		passwordHash,
	)

	if err != nil {
		return err
	}

	user, err := s.Repo.FindUserByEmail(email)

	if err != nil {
		return err
	}

	return s.Repo.RevokeAllUserSessions(
		user.ID,
		"password_changed",
	)
}
