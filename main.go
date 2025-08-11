package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/briandowns/spinner"
	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type Config struct {
	WatchDir        string `yaml:"watch_dir"`
	Endpoint        string `yaml:"endpoint"`
	Model           string `yaml:"model"`
	Instruction     string `yaml:"instruction"`
	RemoveProcessed bool   `yaml:"remove_processed"`
}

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
	config, err := loadConfig("config.yaml")
	if err != nil {
		log.Fatal("Ошибка загрузки конфигурации:", err)
	}
	// Мониторинг
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal("Ошибка создания watcher:", err)
	}

	defer func(watcher *fsnotify.Watcher) {
		err := watcher.Close()
		if err != nil {

		}
	}(watcher)

	err = watcher.Add(config.WatchDir)
	if err != nil {
		log.Fatal("Ошибка добавления директории:", err)
	}

	fmt.Println("🟢 Мониторинг начат:", config.WatchDir)

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			switch {
			case event.Op&fsnotify.Create == fsnotify.Create:
				fmt.Println("📁 Новый файл:", event.Name)
			case event.Op&fsnotify.Write == fsnotify.Write:
				fmt.Println("✏️ Файл изменён:", event.Name)
				process(config.Instruction, config.Endpoint, config.Model, apiKey, event.Name, config.RemoveProcessed)

			case event.Op&fsnotify.Remove == fsnotify.Remove:
				fmt.Println("❌ Файл удалён:", event.Name)
			case event.Op&fsnotify.Rename == fsnotify.Rename:
				fmt.Println("📦 Файл переименован:", event.Name)
			case event.Op&fsnotify.Chmod == fsnotify.Chmod:
				fmt.Println("🔐 Изменены права:", event.Name)
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			fmt.Println("⚠️ Ошибка:", err)
		}
	}
	//Конец Мониторинга
}

func process(instruction, endpoint, model, apiKey, filePath string, removeProcessed bool) {
	// Прочитать содержимое файла
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Ошибка чтения файла:", err)
		return
	}
	content := string(data)

	// Регулярное выражение для поиска текста между :> и <:
	re := regexp.MustCompile(`<:([\s\S]*?):>`)

	// Найти все совпадения
	matches := re.FindAllStringSubmatchIndex(content, -1)

	// Если нет запросов — выходим
	if len(matches) == 0 {
		fmt.Println("Нет необработанных запросов.")
		return
	}

	var result strings.Builder
	lastIndex := 0
	for _, m := range matches {
		start := m[0]
		end := m[1]
		innerStart := m[2]
		innerEnd := m[3]

		fmt.Println("Запрос: ", content[innerStart:innerEnd])

		// Скопировать текст до текущего запроса
		result.WriteString(content[lastIndex:start])

		// Извлечь сам запрос
		query := content[innerStart:innerEnd]

		// Получить ответ от нейросети
		answer, err := getResponseFromAI(endpoint, model, apiKey, query+" "+instruction)
		if err != nil {
			fmt.Println("Ошибка при получении ответа от нейросети:", err)
			return
		}
		fmt.Println("-- Ответ от нейросетки --\n", answer)

		// Записать обновлённый фрагмент: :! запрос !: + ответ
		if !removeProcessed {
			result.WriteString("!:" + query + ":!\n")
		}
		result.WriteString(answer)

		lastIndex = end
	}
	// Добавить оставшийся текст после последнего запроса
	result.WriteString(content[lastIndex:])

	// Записать обратно в файл
	err = os.WriteFile(filePath, []byte(result.String()), 0644)
	if err != nil {
		fmt.Println("Ошибка записи в файл:", err)
		return
	}

	fmt.Println("Ответ успешно записан в файл", filePath)
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func getResponseFromAI(endpoint, model, apiKey, question string) (string, error) {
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

	// Новый модный спиннер
	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond) // используем стиль CharSet[14]
	s.Suffix = " Ждём ответа от нейросети..."
	s.Start()

	resp, err := http.DefaultClient.Do(req)

	s.Stop()      // останавливаем спиннер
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
