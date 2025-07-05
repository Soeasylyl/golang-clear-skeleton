package email

import (
	"fmt"
	"net/smtp"
)

type SMTPPool struct {
	auth  smtp.Auth
	conns chan *smtp.Client
	from  string
}

func NewSMTPPool(host string, port, size int, user, pass, from string) (*SMTPPool, error) {
	addr := fmt.Sprintf("%s:%d", host, port)
	var auth smtp.Auth
	if user != "" {
		auth = smtp.PlainAuth("", user, pass, host)
	}
	pool := make(chan *smtp.Client, size)
	for i := 0; i < size; i++ {
		c, err := smtp.Dial(addr)
		if err != nil {
			return nil, err
		}
		if auth != nil {
			if err := c.Auth(auth); err != nil {
				return nil, err
			}
		}
		pool <- c
	}
	return &SMTPPool{
		auth:  auth,
		conns: pool,
		from:  from,
	}, nil
}

func (p *SMTPPool) Send(to, subj, body string) error {
	c := <-p.conns
	defer func() { p.conns <- c }()

	// 1) MAIL FROM:<p.from>
	if err := c.Mail(p.from); err != nil {
		return err
	}

	// 2) RCPT TO:<to>
	if err := c.Rcpt(to); err != nil {
		return err
	}

	// 3) DATA
	w, err := c.Data()
	if err != nil {
		return err
	}
	defer w.Close()

	// 4) Header and body of the email
	msg := "Subject: " + subj + "\r\n" +
		"From: " + p.from + "\r\n" +
		"To: " + to + "\r\n" +
		"\r\n" + body

	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	return nil
}
