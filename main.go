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

// Processor инкапсулирует конфигурацию и ключ API
type Processor struct {
	Config *Config
	ApiKey string
}

func NewProcessor(config *Config, apiKey string) *Processor {
	return &Processor{
		Config: config,
		ApiKey: apiKey,
	}
}

func (p *Processor) Run() error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("Ошибка создания watcher: %w", err)
	}
	defer watcher.Close()

	err = watcher.Add(p.Config.WatchDir)
	if err != nil {
		return fmt.Errorf("Ошибка добавления директории: %w", err)
	}

	fmt.Println("🟢 Мониторинг начат:", p.Config.WatchDir)

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			p.handleEvent(event)
		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			fmt.Println("⚠️ Ошибка:", err)
		}
	}
}

func (p *Processor) handleEvent(event fsnotify.Event) {
	switch {
	case event.Op&fsnotify.Create == fsnotify.Create:
		fmt.Println("📁 Новый файл:", event.Name)
	case event.Op&fsnotify.Write == fsnotify.Write:
		fmt.Println("✏️ Файл изменён:", event.Name)
		p.ProcessFile(event.Name)
	case event.Op&fsnotify.Remove == fsnotify.Remove:
		fmt.Println("❌ Файл удалён:", event.Name)
	case event.Op&fsnotify.Rename == fsnotify.Rename:
		fmt.Println("📦 Файл переименован:", event.Name)
	case event.Op&fsnotify.Chmod == fsnotify.Chmod:
		fmt.Println("🔐 Изменены права:", event.Name)
	}
}

func (p *Processor) ProcessFile(filePath string) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Ошибка чтения файла:", err)
		return
	}
	content := string(data)

	re := regexp.MustCompile(`<:([\s\S]*?):>`)
	matches := re.FindAllStringSubmatchIndex(content, -1)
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

		query := content[innerStart:innerEnd]
		fmt.Println("Запрос: ", query)

		result.WriteString(content[lastIndex:start])

		answer, err := p.GetResponseFromAI(query + " " + p.Config.Instruction)
		if err != nil {
			fmt.Println("Ошибка при получении ответа от нейросети:", err)
			return
		}
		fmt.Println("-- Ответ от нейросети --\n", answer)

		if !p.Config.RemoveProcessed {
			result.WriteString("!:" + query + ":!\n")
		}
		result.WriteString(answer)

		lastIndex = end
	}

	result.WriteString(content[lastIndex:])

	err = os.WriteFile(filePath, []byte(result.String()), 0644)
	if err != nil {
		fmt.Println("Ошибка записи в файл:", err)
		return
	}

	fmt.Println("Ответ успешно записан в файл", filePath)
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
	config, err := loadConfig("config.yaml")
	if err != nil {
		log.Fatal("Ошибка загрузки конфигурации:", err)
	}

	processor := NewProcessor(config, apiKey)
	if err := processor.Run(); err != nil {
		log.Fatal(err)
	}
}
