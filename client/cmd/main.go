package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type StoreRequest struct {
	Data string `json:"data"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run client.go <data>")
		os.Exit(1)
	}

	data := os.Args[1]

	// making JSON
	reqBody := StoreRequest{
		Data: data,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		panic(err)
	}

	// making Post request
	resp, err := http.Post(
		"http://localhost:8080/store",
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("Response status:", resp.Status)
}
