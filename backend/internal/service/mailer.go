package service

import (
	"fmt"
	"net/smtp"
	"os"
)

type Mailer struct {
	host string
	port string
	user string
	pass string
	from string
}

func NewMailerFromEnv() *Mailer {
	return &Mailer{
		host: os.Getenv("SMTP_HOST"),
		port: os.Getenv("SMTP_PORT"),
		user: os.Getenv("SMTP_USER"),
		pass: os.Getenv("SMTP_PASS"),
		from: os.Getenv("SMTP_FROM"),
	}
}

func (m *Mailer) IsConfigured() bool {
	return m.host != "" && m.port != "" && m.user != "" && m.pass != "" && m.from != ""
}

func (m *Mailer) SendConfirmation(to, subject, body string) error {
	if !m.IsConfigured() {
		return nil
	}
	addr := fmt.Sprintf("%s:%s", m.host, m.port)
	auth := smtp.PlainAuth("", m.user, m.pass, m.host)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s", m.from, to, subject, body)
	return smtp.SendMail(addr, auth, m.from, []string{to}, []byte(msg))
}
