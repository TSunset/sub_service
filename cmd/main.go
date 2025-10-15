package main

import (
	"database/sql"
	"net/http"
	"os"

	"sub_service/internal/config"
	"sub_service/internal/handlers"
	"sub_service/internal/repository"
	"sub_service/internal/services"
	"sub_service/pkg/logger"

	_ "github.com/lib/pq"
)

func main() {
	// Инициализация логгера
	logger.Init()

	// Загрузка конфигурации
	cfg := config.LoadConfig()

	// Подключение к базе данных
	db, err := sql.Open("postgres", cfg.GetDBConnStr())
	if err != nil {
		logger.Log.Error(nil, "failed to connect db", map[string]interface{}{"error": err.Error()})
		os.Exit(1)
	}
	defer db.Close()

	// Инициализация слоёв приложения
	repo := repository.NewSubscriptionRepository(db)
	service := services.NewSubscriptionService(repo)
	router := handlers.NewRouter(service)

	// Запуск HTTP-сервера
	logger.Log.Info(nil, "service started", map[string]interface{}{"port": cfg.Port})
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		logger.Log.Error(nil, "server stopped unexpectedly", map[string]interface{}{"error": err.Error()})
	}
}
