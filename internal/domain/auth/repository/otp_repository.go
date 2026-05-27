package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OTPRepository struct {
	DB *pgxpool.Pool
}

func NewOTPRepository(
	db *pgxpool.Pool,
) *OTPRepository {

	return &OTPRepository{
		DB: db,
	}
}

func (r *OTPRepository) CreateOTP(
	email string,
	code string,
	purpose string,
) error {

	query := `
	insert into user_otps (
		email,
		code,
		purpose,
		expires_at
	)
	values (
		$1,
		$2,
		$3,
		$4
	)
	`

	_, err := r.DB.Exec(
		context.Background(),
		query,
		email,
		code,
		purpose,
		time.Now().Add(5*time.Minute),
	)

	return err
}

func (r *OTPRepository) VerifyOTP(
	email string,
	code string,
	purpose string,
) error {

	query := `
	update user_otps
	set verified_at = now()
	where email = $1
	and code = $2
	and purpose = $3
	and verified_at is null
	and expires_at > now()
	`

	result, err := r.DB.Exec(
		context.Background(),
		query,
		email,
		code,
		purpose,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
