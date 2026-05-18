package email

import (
	"fmt"
	"net/smtp"
	"strings"
)

type Sender interface {
	Send(to, subject, body string) error
}

type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

type SMTPSender struct {
	cfg SMTPConfig
}

func NewSMTPSender(cfg SMTPConfig) *SMTPSender {
	return &SMTPSender{
		cfg: cfg,
	}
}

func (s *SMTPSender) Send(
	to,
	subject,
	body string,
) error {

	addr := fmt.Sprintf(
		"%s:%d",
		s.cfg.Host,
		s.cfg.Port,
	)

	auth := smtp.PlainAuth(
		"",
		s.cfg.User,
		s.cfg.Pass,
		s.cfg.Host,
	)

	msg := strings.Join([]string{
		fmt.Sprintf(
			"From: %s",
			s.cfg.From,
		),
		fmt.Sprintf(
			"To: %s",
			to,
		),
		fmt.Sprintf(
			"Subject: %s",
			subject,
		),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=\"utf-8\"",
		"",
		body,
	}, "\r\n")

	return smtp.SendMail(
		addr,
		auth,
		s.cfg.User,
		[]string{to},
		[]byte(msg),
	)
}