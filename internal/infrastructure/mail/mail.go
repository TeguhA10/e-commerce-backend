package mail

import (
	"fmt"

	gomail "github.com/wneessen/go-mail"
)

type MailService struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func NewMailService(
	host string,
	port int,
	username string,
	password string,
	from string,
) *MailService {

	return &MailService{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	}
}

func (m *MailService) SendOTP(
	email string,
	code string,
) error {

	message := gomail.NewMsg()

	if err := message.From(m.From); err != nil {
		return err
	}

	if err := message.To(email); err != nil {
		return err
	}

	message.Subject(
		"Kode Verifikasi",
	)

	message.SetBodyString(
		gomail.TypeTextHTML,
		fmt.Sprintf(`
			<h2>Kode OTP Anda</h2>
			<p>Kode:</p>
			<h1>%s</h1>
			<p>Berlaku 5 menit</p>
		`, code),
	)

	client, err := gomail.NewClient(
		m.Host,
		gomail.WithPort(m.Port),
		gomail.WithSMTPAuth(
			gomail.SMTPAuthPlain,
		),
		gomail.WithUsername(m.Username),
		gomail.WithPassword(m.Password),
	)

	if err != nil {
		return err
	}

	return client.DialAndSend(
		message,
	)
}
