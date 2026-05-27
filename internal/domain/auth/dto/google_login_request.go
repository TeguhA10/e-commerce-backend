package dto

type GoogleLoginRequest struct {
	Token string `json:"token" binding:"required"`
}
