package ports

type Email interface {
	Send(toEmail string, message string) error
}
