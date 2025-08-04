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

// --- Добавляем структуры для разбора JSON ---
type Choice struct {
	Message Message `json:"message"`
}

type ResponseBody struct {
	Choices []Choice `json:"choices"`
}

// функция для удаления содержимого внутри <think>...</think>
func removeThinkTags(text string) string {
	re := regexp.MustCompile(`(?s)<think>.*?</think>`)
	return re.ReplaceAllString(text, "")
}

func main() {
	apiKey := os.Getenv("TOGETHER_API_KEY")
	if apiKey == "" {
		fmt.Println("Ошибка: переменная окружения TOGETHER_API_KEY не установлена.")
		return
	}

	// 1. Считаем вопрос из файла
	contentBytes, err := os.ReadFile("request.txt")
	if err != nil {
		fmt.Println("Ошибка чтения файла request.txt:", err)
		return
	}

	question := strings.TrimSpace(string(contentBytes))
	if question == "" {
		fmt.Println("Файл request.txt пустой")
		return
	}

	body := RequestBody{
		Model: model,
		Messages: []Message{
			{Role: "user", Content: question},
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

	// Распарсить JSON-ответ в структуры
	var response ResponseBody
	err = json.Unmarshal(respBody, &response)
	if err != nil {
		fmt.Println("Ошибка парсинга JSON ответа:", err)
		return
	}

	if len(response.Choices) == 0 {
		fmt.Println("В ответе отсутствуют choices")
		return
	}

	// Получить только поле content из первого выбора
	responseText := removeThinkTags(response.Choices[0].Message.Content)

	// 2. Запишем в файл request.txt вопрос + разделитель + ответ
	f, err := os.OpenFile("request.txt", os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Ошибка открытия файла для дозаписи:", err)
		return
	}
	defer f.Close()

	separator := "\n\n--- Ответ нейросети ---\n\n"

	if _, err := f.WriteString(separator + responseText + "\n"); err != nil {
		fmt.Println("Ошибка записи ответа в файл:", err)
		return
	}

	fmt.Println("Ответ успешно записан в файл request.txt")
}
