// Package mail sends plain-text messages through any SMTP server.
package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"time"
)

type Message struct {
	To, Subject, Text string
}

type Sender interface {
	Send(ctx context.Context, message Message) error
}

const timeout = 20 * time.Second

// SMTP is configured by one address: smtp://user:password@host:587 (STARTTLS)
// or smtps://user:password@host:465 (TLS from the start).
type SMTP struct {
	host, port, user, password string
	implicitTLS                bool
	from                       netmail.Address
}

func NewSMTP(address, from string) (*SMTP, error) {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "smtp" && u.Scheme != "smtps") || u.Hostname() == "" || u.Port() == "" {
		// the address holds a password, so it is not repeated here
		return nil, errors.New("SMTP_URL must look like smtp://user:password@host:587")
	}
	sender, err := netmail.ParseAddress(from)
	if err != nil {
		return nil, errors.New("MAIL_FROM must be an email address")
	}
	password, _ := u.User.Password()
	return &SMTP{u.Hostname(), u.Port(), u.User.Username(), password, u.Scheme == "smtps", *sender}, nil
}

// build renders the message. Header values never come with line breaks.
func build(from netmail.Address, message Message) (string, []byte, error) {
	to, err := netmail.ParseAddress(message.To)
	if err != nil || strings.ContainsAny(message.To+message.Subject, "\r\n") {
		return "", nil, errors.New("mail: invalid recipient or subject")
	}
	var body strings.Builder
	fmt.Fprintf(&body, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\n",
		from.String(), to.String(), mime.QEncoding.Encode("utf-8", message.Subject), time.Now().Format(time.RFC1123Z))
	body.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	writer := quotedprintable.NewWriter(&body)
	writer.Write([]byte(message.Text))
	writer.Close()
	return to.Address, []byte(body.String()), nil
}

func (s *SMTP) Send(ctx context.Context, message Message) error {
	recipient, data, err := build(s.from, message)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(s.host, s.port))
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	conn.SetDeadline(deadline)
	secure := &tls.Config{ServerName: s.host}
	if s.implicitTLS {
		conn = tls.Client(conn, secure)
	}
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return err
	}
	defer client.Close()
	local := s.host == "localhost" || s.host == "127.0.0.1"
	if !s.implicitTLS {
		if offered, _ := client.Extension("STARTTLS"); offered {
			if err := client.StartTLS(secure); err != nil {
				return err
			}
		} else if !local {
			// messages carry sign-in links: never send them in the clear
			return errors.New("mail: the server does not offer STARTTLS")
		}
	}
	if s.user != "" {
		if err := client.Auth(smtp.PlainAuth("", s.user, s.password, s.host)); err != nil {
			return err
		}
	}
	if err := client.Mail(s.from.Address); err != nil {
		return err
	}
	if err := client.Rcpt(recipient); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	// the server accepted the message: a failed goodbye must not send it again
	if err := client.Quit(); err != nil {
		slog.Warn("mail was accepted, but closing the connection failed")
	}
	return nil
}

// Console prints messages instead of sending them. It is for local development
// only: the log then contains working sign-in links.
type Console struct{}

func (Console) Send(_ context.Context, message Message) error {
	slog.Info("mail not sent, no SMTP_URL", "to", message.To, "subject", message.Subject)
	fmt.Println(message.Text)
	return nil
}
