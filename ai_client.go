package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/briandowns/spinner"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type RequestBody struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Choice struct {
	Message Message `json:"message"`
}

type ResponseBody struct {
	Choices []Choice `json:"choices"`
}

func removeThinkTags(text string) string {
	re := regexp.MustCompile(`(?s)<think>.*?</think>`)
	return re.ReplaceAllString(text, "")
}

func (p *Processor) GetResponseFromAI(question string) (string, error) {
	body := RequestBody{
		Model: p.Config.Model,
		Messages: []Message{
			{Role: "user", Content: question},
		},
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("ошибка сериализации JSON: %w", err)
	}

	req, err := http.NewRequest("POST", p.Config.Endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("ошибка создания запроса: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.ApiKey)
	req.Header.Set("Content-Type", "application/json")

	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Suffix = " Ждём ответа от нейросети..."
	s.Start()

	resp, err := http.DefaultClient.Do(req)

	s.Stop()
	fmt.Println()

	if err != nil {
		return "", fmt.Errorf("ошибка отправки запроса: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения ответа: %w", err)
	}

	var parsed ResponseBody
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("ошибка парсинга JSON: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("в ответе отсутствуют choices")
	}

	return removeThinkTags(parsed.Choices[0].Message.Content), nil
}
