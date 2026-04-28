package sms

type Request struct {
	Number string `json:"number"`
	Text   string `json:"text"`
}
