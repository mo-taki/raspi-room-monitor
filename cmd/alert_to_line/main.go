package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type Message struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type RequestBody struct {
	To       string    `json:"to"`
	Messages []Message `json:"messages"`
}

const (
	ENDPOINT = "https://api.line.me/v2/bot/message/push"
)

func sendMessage(message string) {
	userID := os.Getenv("LINE_USER_ID")
	token := os.Getenv("LINE_CHANNEL_ACCESS_TOKEN")
	if userID == "" || token == "" {
		log.Fatal("LINE_USER_ID or LINE_CHANNEL_ACCESS_TOKEN is empty.")
	}

	requestBody := RequestBody{
		To: userID,
		Messages: []Message{
			{
				Type: "text",
				Text: message,
			},
		},
	}

	jsonString, err := json.Marshal(requestBody)
	if err != nil {
		log.Fatal(err)
	}
	req, err := http.NewRequest("POST", ENDPOINT, bytes.NewBuffer(jsonString))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := new(http.Client)
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	byteArray, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("LINE API returned %v: %s", resp.StatusCode, byteArray)
	}

	fmt.Printf("%#v\n", string(byteArray))

}

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		log.Fatal("usage: alert_to_line test | alert_to_line HOST|SERVICE <nagios args...>")
	}
	if args[0] == "test" {
		sendMessage("Test Message")
		return
	}

	alertType := args[0]
	var alertMsg string
	var stateIcon string

	if alertType == "SERVICE" {
		switch args[5] {
		case "OK":
			stateIcon = "✅"
		case "WARNING":
			stateIcon = "⚠️"
		case "CRITICAL":
			stateIcon = "🚫"
		case "UNKNOWN":
			stateIcon = "❓"
		default:
			stateIcon = "📛"
		}
	} else if alertType == "HOST" {
		switch args[3] {
		case "UP":
			stateIcon = "✅"
		case "DOWN":
			stateIcon = "🚫"
		case "UNREACHABLE":
			stateIcon = "❓"
		default:
			stateIcon = "📛"
		}
	} else {
		log.Fatal("first arg is not HOST or SERVICE")
	}

	switch alertType {
	case "HOST":
		alertMsg = fmt.Sprintf("%v %v %v\nHost: %v\n\n %v", args[0], args[3], stateIcon, args[2], args[5])
	case "SERVICE":
		alertMsg = fmt.Sprintf("%v %v %v %v\nHost: %v\n\n%v", args[0], args[2], args[5], stateIcon, args[3], args[7])
	default:
		log.Fatal("first arg is not HOST or SERVICE")
	}

	sendMessage(alertMsg)
}
