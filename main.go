package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const endpoint = "https://api.together.xyz/v1/chat/completions"
const model = "deepseek-ai/DeepSeek-R1-Distill-Llama-70B-free"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type RequestBody struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

func main() {
	apiKey := os.Getenv("TOGETHER_API_KEY")
	if apiKey == "" {
		fmt.Println("Ошибка: переменная окружения TOGETHER_API_KEY не установлена.")
		return
	}

	// Чтение вопроса от пользователя
	fmt.Print("Введите ваш вопрос: ")
	reader := bufio.NewReader(os.Stdin)
	userInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Ошибка чтения ввода:", err)
		return
	}
	userInput = strings.TrimSpace(userInput)

	body := RequestBody{
		Model: model,
		Messages: []Message{
			{
				Role:    "user",
				Content: userInput,
			},
		},
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		fmt.Println("Ошибка сериализации JSON:", err)
		return
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Ошибка создания запроса:", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Ошибка отправки запроса:", err)
		return
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Ошибка чтения ответа:", err)
		return
	}

	fmt.Println("Ответ нейросети:\n", string(respBody))
}
