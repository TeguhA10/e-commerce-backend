package email

import (
	gomail "github.com/wneessen/go-mail"
)

type SMTPProvider struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func NewSMTPProvider(
	host string,
	port int,
	username string,
	password string,
	from string,
) *SMTPProvider {

	return &SMTPProvider{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	}
}

func (p *SMTPProvider) Send(
	to string,
	subject string,
	body string,
) error {

	message := gomail.NewMsg()

	if err := message.From(
		p.From,
	); err != nil {
		return err
	}

	if err := message.To(
		to,
	); err != nil {
		return err
	}

	message.Subject(subject)

	message.SetBodyString(
		gomail.TypeTextHTML,
		body,
	)

	client, err := gomail.NewClient(
		p.Host,
		gomail.WithPort(p.Port),
		gomail.WithSMTPAuth(
			gomail.SMTPAuthPlain,
		),
		gomail.WithUsername(
			p.Username,
		),
		gomail.WithPassword(
			p.Password,
		),
	)

	if err != nil {
		return err
	}

	return client.DialAndSend(
		message,
	)
}
