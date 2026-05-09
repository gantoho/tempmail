package smtpd

import (
	"io"
	"log"
	"strings"

	"github.com/emersion/go-smtp"

	"tempmail/internal/parser"
	"tempmail/internal/storage"
)

type Backend struct {
	Domains []string
	Store   *storage.Store
}

func (b *Backend) NewSession(_ *smtp.Conn) (smtp.Session, error) {
	return &Session{
		domains: b.Domains,
		store:   b.Store,
	}, nil
}

type Session struct {
	domains []string
	store   *storage.Store
	from    string
	to      string
}

func (s *Session) Mail(from string, opts *smtp.MailOptions) error {
	s.from = from
	return nil
}

func (s *Session) Rcpt(to string, opts *smtp.RcptOptions) error {
	s.to = strings.Trim(to, "<>")
	return nil
}

func (s *Session) Data(r io.Reader) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	email, err := parser.Parse(s.from, s.to, raw)
	if err != nil {
		log.Printf("Failed to parse email: %v", err)
		return err
	}

	s.store.Append(s.to, email)

	log.Printf("Received email: ID=%s, From=%s, To=%s, Subject=%s", email.ID, email.From, email.To, email.Subject)

	return nil
}

func (s *Session) Reset() {
	s.from = ""
	s.to = ""
}

func (s *Session) Logout() error {
	return nil
}