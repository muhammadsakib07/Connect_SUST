package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

type OTPMailer interface {
	Validate() error
	SendOTP(context.Context, string, string) error
}

type SMTPMailer struct {
	host     string
	port     string
	username string
	password string
	from     string
}

func NewSMTPMailerFromEnv() *SMTPMailer {
	return &SMTPMailer{
		host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
		port:     strings.TrimSpace(os.Getenv("SMTP_PORT")),
		username: os.Getenv("SMTP_USERNAME"),
		password: os.Getenv("SMTP_PASSWORD"),
		from:     strings.TrimSpace(os.Getenv("SMTP_FROM")),
	}
}

func (m *SMTPMailer) Validate() error {
	missing := make([]string, 0, 5)
	required := []struct {
		name  string
		value string
	}{
		{"SMTP_HOST", m.host},
		{"SMTP_PORT", m.port},
		{"SMTP_USERNAME", m.username},
		{"SMTP_PASSWORD", m.password},
		{"SMTP_FROM", m.from},
	}
	for _, item := range required {
		name, value := item.name, item.value
		if strings.TrimSpace(value) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required email configuration: %s", strings.Join(missing, ", "))
	}

	port, err := strconv.Atoi(m.port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("SMTP_PORT must be a valid TCP port")
	}

	if strings.ContainsAny(m.host, "\r\n/") {
		return fmt.Errorf("SMTP_HOST is invalid")
	}

	address, err := mail.ParseAddress(m.from)
	if err != nil || address.Address == "" || strings.ContainsAny(m.from, "\r\n") {
		return fmt.Errorf("SMTP_FROM must be a valid email address")
	}
	return nil
}

func (m *SMTPMailer) SendOTP(ctx context.Context, recipient, code string) error {
	if err := m.Validate(); err != nil {
		return err
	}

	from, _ := mail.ParseAddress(m.from)
	to, err := mail.ParseAddress(recipient)
	if err != nil {
		return fmt.Errorf("invalid recipient address")
	}

	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(m.host, m.port))
	if err != nil {
		return fmt.Errorf("could not connect to SMTP server")
	}
	defer conn.Close()

	deadline := time.Now().Add(10 * time.Second)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("could not set SMTP deadline")
	}

	client, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return fmt.Errorf("could not initialize SMTP client")
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); !ok {
		return fmt.Errorf("SMTP server does not support STARTTLS")
	}
	if err := client.StartTLS(&tls.Config{
		ServerName: m.host,
		MinVersion: tls.VersionTLS12,
	}); err != nil {
		return fmt.Errorf("could not establish SMTP TLS")
	}

	if err := client.Auth(smtp.PlainAuth("", m.username, m.password, m.host)); err != nil {
		return fmt.Errorf("SMTP authentication failed")
	}
	if err := client.Mail(from.Address); err != nil {
		return fmt.Errorf("SMTP sender was rejected")
	}
	if err := client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("SMTP recipient was rejected")
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("could not start SMTP message")
	}
	message := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: ConnectSUST email verification\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nYour ConnectSUST verification code is %s. It expires in 5 minutes.\r\n",
		from.String(),
		to.String(),
		code,
	)
	if _, err := writer.Write([]byte(message)); err != nil {
		_ = writer.Close()
		return fmt.Errorf("could not write SMTP message")
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("SMTP server rejected the message")
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("SMTP session did not close cleanly")
	}

	return nil
}
