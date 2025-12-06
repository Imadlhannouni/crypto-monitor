package notifier

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func SendDiscordAlert(webhookurl string, content string) error {
	payload := map[string]string{
		"content": content,
	}
	body, _ := json.Marshal(payload)

	_, err := http.Post(webhookurl, "application/json", bytes.NewBuffer(body))

	return err
}
