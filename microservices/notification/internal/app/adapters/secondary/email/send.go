package email

import "gopkg.in/gomail.v2"

func (e *Email) Send(toEmail string, message string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", e.config.FromEmail)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Verification Code")
	m.SetBody("text/html", message)

	if err := e.dialer.DialAndSend(m); err != nil {
		return err
	}

	return nil
}
