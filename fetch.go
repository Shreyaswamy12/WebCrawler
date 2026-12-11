package main

import (
	"io"
	"net/http"
	"time"
)

var postmanClient = &http.Client{Timeout: 15 * time.Second}

func sendPostman(address string) ([]byte, error) {
	delivery, err := postmanClient.Get(address)
	if err != nil {
		return nil, err
	}
	defer delivery.Body.Close()

	letter, err := io.ReadAll(delivery.Body)
	if err != nil {
		return nil, err
	}

	return letter, nil
}
