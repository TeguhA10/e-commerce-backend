package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TeguhA10/e-commerce-backend/internal/domain/user/entity"
)

type AuthRepository struct {
	DB *pgxpool.Pool
}

func NewAuthRepository(
	db *pgxpool.Pool,
) *AuthRepository {

	return &AuthRepository{
		DB: db,
	}
}

func (r *AuthRepository) FindUserByEmail(
	email string,
) (*entity.User, error) {

	query := `
	select
		id,
		name,
		email
	from users
	where email = $1
	limit 1
	`

	row := r.DB.QueryRow(
		context.Background(),
		query,
		email,
	)

	var user entity.User

	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
	)

	if err != nil {

		// USER BELUM ADA
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		// ERROR DB ASLI
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) CreateUser(
	user *entity.User,
) error {

	query := `
	insert into users (
		id,
		name,
		email
	)
	values ($1, $2, $3)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		user.ID,
		user.Name,
		user.Email,
	)

	return err
}

func (r *AuthRepository) CreateCredential(
	userID string,
	passwordHash string,
) error {

	query := `
	insert into user_credentials (
		user_id,
		password_hash
	)
	values ($1, $2)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		userID,
		passwordHash,
	)

	return err
}

func (r *AuthRepository) FindUserCredentialByEmail(
	email string,
) (*entity.User, error) {

	query := `
	select
		u.id,
		u.name,
		u.email,
		uc.password_hash
	from users u
	join user_credentials uc
		on uc.user_id = u.id
	where u.email = $1
	limit 1
	`

	row := r.DB.QueryRow(
		context.Background(),
		query,
		email,
	)

	var user entity.User

	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) CreateSession(
	userID string,
	refreshTokenHash string,
	userAgent string,
	ipAddress string,
) error {

	query := `
	insert into user_sessions (
		user_id,
		refresh_token_hash,
		user_agent,
		ip_address,
		expires_at
	)
	values (
		$1,
		$2,
		$3,
		$4,
		now() + interval '30 days'
	)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		userID,
		refreshTokenHash,
		userAgent,
		ipAddress,
	)

	return err
}

func (r *AuthRepository) FindSessionByRefreshHash(
	hash string,
) (string, error) {

	query := `
	select user_id
	from user_sessions
	where refresh_token_hash = $1
	and revoked_at is null
	and expires_at > now()
	limit 1
	`

	var userID string

	err := r.DB.QueryRow(
		context.Background(),
		query,
		hash,
	).Scan(&userID)

	if err != nil {
		return "", err
	}

	return userID, nil
}

func (r *AuthRepository) RevokeSession(
	hash string,
	reason string,
) error {

	query := `
	update user_sessions
	set
		revoked_at = now(),
		revoked_reason = $2
	where refresh_token_hash = $1
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		hash,
		reason,
	)

	return err
}

func (r *AuthRepository) FindSocialAccount(
	provider string,
	providerUserID string,
) (*entity.User, error) {

	query := `
	select
		u.id,
		u.name,
		u.email
	from user_social_accounts usa
	join users u on u.id = usa.user_id
	where usa.provider = $1
	and usa.provider_user_id = $2
	limit 1
	`

	row := r.DB.QueryRow(
		context.Background(),
		query,
		provider,
		providerUserID,
	)

	var user entity.User

	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) CreateSocialAccount(
	userID string,
	provider string,
	providerUserID string,
	email string,
) error {

	query := `
	insert into user_social_accounts (
		user_id,
		provider,
		provider_user_id,
		provider_email
	)
	values ($1, $2, $3, $4)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		userID,
		provider,
		providerUserID,
		email,
	)

	return err
}

func (r *AuthRepository) MarkEmailVerified(
	email string,
) error {

	query := `
	update users
	set email_verified_at = now()
	where email = $1
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		email,
	)

	return err
}

func (r *AuthRepository) UpdatePassword(
	email string,
	passwordHash string,
) error {

	query := `
	update user_credentials uc
	set
		password_hash = $1,
		password_changed_at = now()
	from users u
	where u.id = uc.user_id
	and u.email = $2
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		passwordHash,
		email,
	)

	return err
}

func (r *AuthRepository) RevokeAllUserSessions(
	userID string,
	reason string,
) error {

	query := `
	update user_sessions
	set
		revoked_at = now(),
		revoked_reason = $2
	where user_id = $1
	and revoked_at is null
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		userID,
		reason,
	)

	return err
}

func (r *AuthRepository) IsRefreshTokenReused(
	hash string,
) (bool, error) {

	query := `
	select exists(
		select 1
		from user_sessions
		where refresh_token_hash = $1
		and revoked_at is not null
	)
	`

	var exists bool

	err := r.DB.QueryRow(
		context.Background(),
		query,
		hash,
	).Scan(&exists)

	return exists, err
}
