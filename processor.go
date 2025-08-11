package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/fsnotify/fsnotify"
)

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
		return fmt.Errorf("ошибка создания watcher: %w", err)
	}
	defer func(watcher *fsnotify.Watcher) {
		err := watcher.Close()
		if err != nil {

		}
	}(watcher)

	err = watcher.Add(p.Config.WatchDir)
	if err != nil {
		return fmt.Errorf("ошибка добавления директории: %w", err)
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
	var lastIndex = 0
	for _, m := range matches {
		start, end, innerStart, innerEnd := m[0], m[1], m[2], m[3]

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
