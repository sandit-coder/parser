package ports

type SMS interface {
	Send(phone string, text string) error
}
