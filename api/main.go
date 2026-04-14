package main

import (
    "log"
    "net/http"
    "github.com/fiwle/todo-api/internal/db"
    "github.com/fiwle/todo-api/internal/handlers"
    "github.com/fiwle/todo-api/internal/repository"
    "github.com/fiwle/todo-api/internal/router"
    "github.com/fiwle/todo-api/internal/service"
)

func main() {
    database, err := db.InitDB("./todo.db")
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer database.Close()

    repo := repository.NewTaskRepository(database)
    taskService := service.NewTaskService(repo)
    taskHandler := handlers.NewTaskHandler(taskService)

    r := router.NewRouter(taskHandler)

    port := ":8080"
    log.Printf("Server is running on port %s", port)
    if err := http.ListenAndServe(port, r); err != nil {
        log.Fatal(err)
    }
}