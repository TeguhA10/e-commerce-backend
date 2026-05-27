package utils

import (
	"context"

	"google.golang.org/api/idtoken"
)

type GoogleUser struct {
	GoogleID string
	Email    string
	Name     string
	Picture  string
}

func VerifyGoogleToken(
	token string,
	clientID string,
) (*GoogleUser, error) {

	payload, err := idtoken.Validate(
		context.Background(),
		token,
		clientID,
	)

	if err != nil {
		return nil, err
	}

	user := &GoogleUser{
		GoogleID: payload.Subject,
		Email:    payload.Claims["email"].(string),
		Name:     payload.Claims["name"].(string),
		Picture:  payload.Claims["picture"].(string),
	}

	return user, nil
}
