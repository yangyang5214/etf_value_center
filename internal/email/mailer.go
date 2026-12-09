package email

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/smtp"
	"strings"
)

type Mailer struct {
	cfg Config
}

func NewMailer(cfg Config) *Mailer {
	return &Mailer{cfg: cfg}
}

func (m *Mailer) From() string {
	return m.cfg.From
}

func (m *Mailer) Send(to, subject, plain, html string) error {
	to = strings.TrimSpace(strings.ToLower(to))
	if to == "" {
		return fmt.Errorf("empty recipient")
	}
	addr := fmt.Sprintf("%s:%d", m.cfg.SMTPHost, m.cfg.SMTPPort)
	auth := smtp.PlainAuth("", m.cfg.From, m.cfg.Password, m.cfg.SMTPHost)
	msg := buildMIMEMessage(m.cfg.From, to, subject, plain, html)
	return smtp.SendMail(addr, auth, m.cfg.From, []string{to}, msg)
}

func encodeSubjectUTF8(s string) string {
	return "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(s)) + "?="
}

func buildMIMEMessage(from, to, subject, plain, html string) []byte {
	var buf bytes.Buffer
	boundary := "etf-value-center-boundary"
	buf.WriteString("From: " + from + "\r\n")
	buf.WriteString("To: " + to + "\r\n")
	buf.WriteString("Subject: " + encodeSubjectUTF8(subject) + "\r\n")
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString("Content-Type: multipart/alternative; boundary=" + boundary + "\r\n")
	buf.WriteString("\r\n")

	writePart := func(contentType, body string) {
		buf.WriteString("--" + boundary + "\r\n")
		buf.WriteString("Content-Type: " + contentType + "; charset=UTF-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
		buf.WriteString(body)
		buf.WriteString("\r\n")
	}
	writePart("text/plain", plain)
	if html != "" {
		writePart("text/html", html)
	}
	buf.WriteString("--" + boundary + "--\r\n")
	return buf.Bytes()
}
