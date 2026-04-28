package sms

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

func (s *SMS) Send(phone string, text string) error {
	body := Request{
		Number: phone,
		Text:   text,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		"POST",
		"https://api.exolve.ru/messaging/v1/SendSMS",
		bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+s.Config.ApiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			s.logger.Error(err.Error())
		}
	}(resp.Body)

	return nil
}
