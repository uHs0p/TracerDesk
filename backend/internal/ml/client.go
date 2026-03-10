package ml

import (
	"bytes"
	"io"
	"net/http"
	"time"
)

func Health(baseURL string, timeout time.Duration) (int, error) {
	client := &http.Client{Timeout: timeout}
	response, err := client.Get(baseURL + "/health")
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	return response.StatusCode, nil
}

func Classify(baseURL string, timeout time.Duration, payload []byte) (int, []byte, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/classify", bytes.NewBuffer(payload))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, body, nil
}
