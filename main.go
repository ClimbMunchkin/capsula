package main

import (
	"fmt"
	"log"
	"os"
)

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
