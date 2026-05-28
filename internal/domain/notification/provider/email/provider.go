package email

type Provider interface {
	Send(
		to string,
		subject string,
		body string,
	) error
}
