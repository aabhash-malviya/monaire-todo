package main

import (
	"github.com/aabhash-malviya/monaire-todo/handler"
	"github.com/aabhash-malviya/monaire-todo/store"
	"github.com/gin-gonic/gin"
)

func main() {
	store := store.NewStore()
	handler := handler.NewHandler(store)

	r := gin.Default()

	r.POST("/todos", handler.CreateTodo)
	r.GET("/todos", handler.ListTodos)
	r.GET("/todos/:id", handler.GetTodo)
	r.PUT("/todos/:id", handler.UpdateTodo)
	r.DELETE("/todos/:id", handler.DeleteTodo)

	r.Run(":8080")
}