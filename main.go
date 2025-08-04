package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	endpoint = "https://api.together.xyz/v1/chat/completions"
	model    = "deepseek-ai/DeepSeek-R1-Distill-Llama-70B-free"
	filePath = "request.txt"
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

func main() {
	apiKey := os.Getenv("TOGETHER_API_KEY")
	if apiKey == "" {
		fmt.Println("Ошибка: переменная окружения TOGETHER_API_KEY не установлена.")
		return
	}

	question, err := readQuestionFromFile(filePath)
	if err != nil {
		fmt.Println("Ошибка чтения вопроса:", err)
		return
	}

	responseText, err := getResponseFromAI(apiKey, question)
	if err != nil {
		fmt.Println("Ошибка при получении ответа от нейросети:", err)
		return
	}

	if err := appendResponseToFile(filePath, responseText); err != nil {
		fmt.Println("Ошибка записи в файл:", err)
		return
	}

	fmt.Println("Ответ успешно записан в файл request.txt")
}

// спиннер: отображает крутящуюся пиктограмму в терминале
func startSpinner(stopChan <-chan struct{}) {
	chars := []rune{'|', '/', '-', '\\'}
	i := 0
	for {
		select {
		case <-stopChan:
			fmt.Print("\r") // очистить спиннер
			return
		default:
			fmt.Printf("\rОжидание ответа %c", chars[i%len(chars)])
			time.Sleep(100 * time.Millisecond)
			i++
		}
	}
}

func readQuestionFromFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	question := strings.TrimSpace(string(data))
	if question == "" {
		return "", fmt.Errorf("файл %s пустой", path)
	}
	return question, nil
}

func getResponseFromAI(apiKey, question string) (string, error) {
	body := RequestBody{
		Model: model,
		Messages: []Message{
			{Role: "user", Content: question},
		},
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("ошибка сериализации JSON: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("ошибка создания запроса: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	// Запускаем спиннер
	stopSpinner := make(chan struct{})
	go startSpinner(stopSpinner)

	resp, err := http.DefaultClient.Do(req)

	// Останавливаем спиннер
	close(stopSpinner)
	fmt.Println() // перевод строки после спиннера

	if err != nil {
		return "", fmt.Errorf("ошибка отправки запроса: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			// обработка ошибки закрытия
		}
	}(resp.Body)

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

	cleaned := removeThinkTags(parsed.Choices[0].Message.Content)
	return cleaned, nil
}

func appendResponseToFile(path, response string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer func(f *os.File) {
		err := f.Close()
		if err != nil {

		}
	}(f)

	separator := "\n\n--- Ответ нейросети ---\n\n"
	_, err = f.WriteString(separator + response + "\n")
	return err
}

func removeThinkTags(text string) string {
	re := regexp.MustCompile(`(?s)<think>.*?</think>`)
	return re.ReplaceAllString(text, "")
}
