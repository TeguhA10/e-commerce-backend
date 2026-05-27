package dto

type RequestPasswordResetRequest struct {
	Email string `json:"email" binding:"required,email"`
}
