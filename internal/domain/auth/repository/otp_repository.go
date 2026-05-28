package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TeguhA10/e-commerce-backend/internal/domain/auth/utils"
)

type OTPRepository struct {
	DB                       *pgxpool.Pool
	OTPExpireMinutes         int
	OTPResendCooldownSeconds int
	OTPMaxAttempts           int
	OTPMaxResendPerHour      int
}

func NewOTPRepository(
	db *pgxpool.Pool,
	otpExpireMinutes int,
	otpResendCooldownSeconds int,
	otpMaxAttempts int,
	otpMaxResendPerHour int,
) *OTPRepository {

	return &OTPRepository{
		DB:                       db,
		OTPExpireMinutes:         otpExpireMinutes,
		OTPResendCooldownSeconds: otpResendCooldownSeconds,
		OTPMaxAttempts:           otpMaxAttempts,
		OTPMaxResendPerHour:      otpMaxResendPerHour,
	}
}

func (r *OTPRepository) CreateOTP(
	email string,
	code string,
	purpose string,
) error {

	ctx := context.Background()

	// =========================================
	// CHECK RESEND COOLDOWN
	// =========================================

	var lastSentAt *time.Time

	cooldownQuery := `
	select last_sent_at
	from user_otps
	where email = $1
	and purpose = $2
	order by created_at desc
	limit 1
	`

	_ = r.DB.QueryRow(
		ctx,
		cooldownQuery,
		email,
		purpose,
	).Scan(&lastSentAt)

	if lastSentAt != nil {

		nextAllowed := lastSentAt.Add(
			time.Duration(
				r.OTPResendCooldownSeconds,
			) * time.Second,
		)

		if time.Now().Before(nextAllowed) {
			return errors.New(
				"please wait before requesting another otp",
			)
		}
	}

	// =========================================
	// REVOKE OLD OTP
	// =========================================

	revokeQuery := `
	update user_otps
	set revoked_at = now()
	where email = $1
	and purpose = $2
	and revoked_at is null
	`

	_, err := r.DB.Exec(
		ctx,
		revokeQuery,
		email,
		purpose,
	)

	if err != nil {
		return err
	}

	// =========================================
	// CREATE OTP
	// =========================================

	insertQuery := `
	insert into user_otps (
		email,
		code,
		purpose,
		attempts,
		resend_count,
		expires_at,
		last_sent_at
	)
	values (
		$1,
		$2,
		$3,
		0,
		0,
		$4,
		now()
	)
	`

	_, err = r.DB.Exec(
		ctx,
		insertQuery,
		email,
		utils.HashOTP(code),
		purpose,
		time.Now().Add(
			time.Duration(
				r.OTPExpireMinutes,
			)*time.Minute,
		),
	)

	return err
}

func (r *OTPRepository) VerifyOTP(
	email string,
	code string,
	purpose string,
) error {

	ctx := context.Background()

	hashedCode := utils.HashOTP(
		code,
	)

	// =========================================
	// VERIFY OTP
	// =========================================

	query := `
	update user_otps
	set verified_at = now()
	where email = $1
	and code = $2
	and purpose = $3
	and verified_at is null
	and expires_at > now()
	and attempts < $4
	`

	result, err := r.DB.Exec(
		ctx,
		query,
		email,
		hashedCode,
		purpose,
		r.OTPMaxAttempts,
	)

	if err != nil {
		return err
	}

	// =========================================
	// INVALID OTP
	// =========================================

	if result.RowsAffected() == 0 {

		attemptQuery := `
		update user_otps
		set attempts = attempts + 1
		where email = $1
		and purpose = $2
		and verified_at is null
		and expires_at > now()
		`

		_, _ = r.DB.Exec(
			ctx,
			attemptQuery,
			email,
			purpose,
		)

		return errors.New(
			"invalid or expired otp",
		)
	}

	return nil
}
