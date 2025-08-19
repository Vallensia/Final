package main

import (
	"Final/pkg/db"
	"Final/pkg/server"
	"fmt"
	"log"
	"os"
)

func main() {
	// Проверяем существует ли бд
	// Создаем новую или подключаемся к уже существующей
	dbFile, ok := os.LookupEnv("TODO_DBFILE")
	if !ok || dbFile == "" {
		fmt.Println("Переменной окружения TODO_DBFILE не существует, scheduler.db будет создана в текущей директории")
		dbFile = "scheduler.db"
	}
	err := db.Init(dbFile)
	defer db.DB.Close()

	if err != nil {
		panic(err)
	}

	fmt.Println("Запуск сервера")
	errServ := server.Run()
	if errServ != nil {
		log.Fatalf("Сервер не запущен: %v", errServ)
	}
}
