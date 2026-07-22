package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"task-tracker/handlers"
	"task-tracker/repository"

	httpSwagger "github.com/swaggo/http-swagger"
	_ "modernc.org/sqlite"
)

func main() {
	// 1. Инициализируем базу данных
	db, err := sql.Open("sqlite", "./tasks.db")
	if err != nil {
		log.Fatal("Ошибка открытия БД:", err)
	}
	defer db.Close()

	// 2. Создаем таблицу, если ее нет
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		done BOOLEAN DEFAULT 0
	);`
	if _, err := db.Exec(createTableSQL); err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	}

	// 3. Собираем слои приложения (Dependency Injection)
	taskRepo := repository.NewTaskRepository(db)
	taskHandler := handlers.NewTaskHandler(taskRepo)

	// 4. Регистрируем роуты
	http.Handle("/tasks", taskHandler)

	// Отдаем файл swagger.yaml по HTTP
	http.HandleFunc("/swagger.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./swagger.yaml")
	})

	// Подключаем интерактивный интерфейс Swagger UI
	http.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger.yaml"),
	))

	fmt.Println("🚀 Чистый API запущен на http://localhost:8080/tasks")
	fmt.Println("📚 Swagger документация доступна на http://localhost:8080/swagger/index.html")
	log.Fatal(http.ListenAndServe(":8080", nil))
}