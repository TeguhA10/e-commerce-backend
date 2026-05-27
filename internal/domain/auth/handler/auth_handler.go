package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/TeguhA10/e-commerce-backend/internal/domain/auth/dto"
	"github.com/TeguhA10/e-commerce-backend/internal/domain/auth/service"
	"github.com/TeguhA10/e-commerce-backend/internal/shared"
)

type AuthHandler struct {
	Service *service.AuthService
}

func NewAuthHandler(
	service *service.AuthService,
) *AuthHandler {

	return &AuthHandler{
		Service: service,
	}
}

func (h *AuthHandler) Register(
	c *gin.Context,
) {

	var body dto.RegisterRequest

	err := c.ShouldBindJSON(&body)

	if err != nil {
		shared.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	tokens, err := h.Service.Register(
		body.Name,
		body.Email,
		body.Password,
		c.Request.UserAgent(),
		c.ClientIP(),
	)

	if err != nil {
		shared.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	c.SetCookie(
		"access_token",
		tokens.AccessToken,
		60*15,
		"/",
		"",
		false,
		true,
	)

	c.SetCookie(
		"refresh_token",
		tokens.RefreshToken,
		60*60*24*30,
		"/",
		"",
		false,
		true,
	)

	csrfToken := uuid.NewString()

	c.SetCookie(
		"csrf_token",
		csrfToken,
		60*60*24,
		"/",
		"",
		false,
		false,
	)

	shared.Success(c, gin.H{
		"message": "register success",
	})
}

func (h *AuthHandler) Login(
	c *gin.Context,
) {

	var body dto.LoginRequest

	err := c.ShouldBindJSON(&body)

	if err != nil {
		shared.Error(c, 400, err.Error())
		return
	}

	tokens, err := h.Service.Login(
		body.Email,
		body.Password,
		c.Request.UserAgent(),
		c.ClientIP(),
	)

	if err != nil {
		shared.Error(c, 401, err.Error())
		return
	}

	c.SetCookie(
		"access_token",
		tokens.AccessToken,
		60*15,
		"/",
		"",
		false,
		true,
	)

	c.SetCookie(
		"refresh_token",
		tokens.RefreshToken,
		60*60*24*30,
		"/",
		"",
		false,
		true,
	)

	csrfToken := uuid.NewString()

	c.SetCookie(
		"csrf_token",
		csrfToken,
		60*60*24,
		"/",
		"",
		false,
		false,
	)

	shared.Success(c, gin.H{
		"message": "login success",
	})
}

func (h *AuthHandler) GoogleLogin(
	c *gin.Context,
) {

	var body dto.GoogleLoginRequest

	err := c.ShouldBindJSON(&body)

	if err != nil {
		shared.Error(c, 400, err.Error())
		return
	}

	tokens, err := h.Service.GoogleLogin(
		body.Token,
		c.Request.UserAgent(),
		c.ClientIP(),
	)

	if err != nil {
		shared.Error(c, 401, err.Error())
		return
	}

	c.SetCookie(
		"access_token",
		tokens.AccessToken,
		60*15,
		"/",
		"",
		false,
		true,
	)

	c.SetCookie(
		"refresh_token",
		tokens.RefreshToken,
		60*60*24*30,
		"/",
		"",
		false,
		true,
	)

	csrfToken := uuid.NewString()

	c.SetCookie(
		"csrf_token",
		csrfToken,
		60*60*24,
		"/",
		"",
		false,
		false,
	)

	shared.Success(c, gin.H{
		"message": "google login success",
	})
}

func (h *AuthHandler) Me(
	c *gin.Context,
) {

	userID := c.GetString("user_id")

	shared.Success(c, gin.H{
		"user_id": userID,
	})
}

func (h *AuthHandler) Logout(
	c *gin.Context,
) {

	c.SetCookie(
		"access_token",
		"",
		-1,
		"/",
		"",
		false,
		true,
	)

	c.SetCookie(
		"refresh_token",
		"",
		-1,
		"/",
		"",
		false,
		true,
	)

	shared.Success(c, gin.H{
		"message": "logout success",
	})
}

func (h *AuthHandler) Refresh(
	c *gin.Context,
) {

	refreshToken, err := c.Cookie("refresh_token")

	if err != nil {
		shared.Error(c, 401, "missing refresh token")
		return
	}

	tokens, err := h.Service.RefreshToken(
		refreshToken,
	)

	if err != nil {
		shared.Error(c, 401, err.Error())
		return
	}

	c.SetCookie(
		"access_token",
		tokens.AccessToken,
		60*15,
		"/",
		"",
		false,
		true,
	)

	c.SetCookie(
		"refresh_token",
		tokens.RefreshToken,
		60*60*24*30,
		"/",
		"",
		false,
		true,
	)

	shared.Success(c, gin.H{
		"message": "token refreshed",
	})
}

func (h *AuthHandler) VerifyEmail(
	c *gin.Context,
) {

	var body dto.VerifyEmailRequest

	err := c.ShouldBindJSON(&body)

	if err != nil {
		shared.Error(c, 400, err.Error())
		return
	}

	err = h.Service.VerifyEmail(
		body.Email,
		body.Code,
	)

	if err != nil {
		shared.Error(c, 400, err.Error())
		return
	}

	shared.Success(c, gin.H{
		"message": "email verified",
	})
}

func (h *AuthHandler) RequestPasswordReset(
	c *gin.Context,
) {

	var body dto.RequestPasswordResetRequest

	err := c.ShouldBindJSON(&body)

	if err != nil {
		shared.Error(c, 400, err.Error())
		return
	}

	err = h.Service.RequestPasswordReset(
		body.Email,
	)

	if err != nil {
		shared.Error(c, 400, err.Error())
		return
	}

	shared.Success(c, gin.H{
		"message": "password reset otp sent",
	})
}

func (h *AuthHandler) ResetPassword(
	c *gin.Context,
) {

	var body dto.ResetPasswordRequest

	err := c.ShouldBindJSON(&body)

	if err != nil {
		shared.Error(c, 400, err.Error())
		return
	}

	err = h.Service.ResetPassword(
		body.Email,
		body.Code,
		body.NewPassword,
	)

	if err != nil {
		shared.Error(c, 400, err.Error())
		return
	}

	shared.Success(c, gin.H{
		"message": "password updated",
	})
}
