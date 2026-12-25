package notify

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// Mailer 发送纯文本邮件，用于找回密码。
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

type SMTPMailer struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func (m *SMTPMailer) Send(ctx context.Context, to, subject, body string) error {
	if ctx == nil {
		return fmt.Errorf("smtp: nil context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	fromAddress, err := mail.ParseAddress(m.From)
	if err != nil {
		return fmt.Errorf("smtp: invalid from address: %w", err)
	}
	toAddress, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("smtp: invalid recipient address: %w", err)
	}
	addr := net.JoinHostPort(m.Host, strconv.Itoa(m.Port))
	var auth smtp.Auth
	if m.Username != "" {
		auth = smtp.PlainAuth("", m.Username, m.Password, m.Host)
	}
	msg := strings.Join([]string{
		"From: " + fromAddress.String(),
		"To: " + toAddress.String(),
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"Content-Transfer-Encoding: 8bit",
		"",
		body,
	}, "\r\n")

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return smtpContextError(ctx, err)
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return err
		}
	}
	stopClose := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopClose()

	client, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		return smtpContextError(ctx, err)
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: m.Host}); err != nil {
			return smtpContextError(ctx, err)
		}
	}
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return smtpContextError(ctx, err)
		}
	}
	if err := client.Mail(fromAddress.Address); err != nil {
		return smtpContextError(ctx, err)
	}
	if err := client.Rcpt(toAddress.Address); err != nil {
		return smtpContextError(ctx, err)
	}
	data, err := client.Data()
	if err != nil {
		return smtpContextError(ctx, err)
	}
	if _, err := data.Write([]byte(msg)); err != nil {
		_ = data.Close()
		return smtpContextError(ctx, err)
	}
	if err := data.Close(); err != nil {
		return smtpContextError(ctx, err)
	}
	return smtpContextError(ctx, client.Quit())
}

func smtpContextError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// LogMailer 在没有配置 SMTP 时使用，只记录未发送状态，不记录收件人或邮件内容。
type LogMailer struct{ Log *slog.Logger }

func (m *LogMailer) Send(_ context.Context, to, subject, body string) error {
	m.Log.Warn("smtp not configured, email not sent")
	return nil
}
