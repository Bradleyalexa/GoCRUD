package main

import (
	//"fmt"
	"errors"
	"net/http"
	"github.com/gin-gonic/gin"
)

type todo struct {
	ID string `json:"id"`
	Task string `json:"item"`
	Completed bool `json:"completed"`
}

var todos = []todo{
	{ID: "1", Task: "Learn Go", Completed: false},
	{ID: "2", Task: "Build a web app", Completed: false},
	{ID: "3", Task: "Deploy the app", Completed: false},
}

func getTodos(context *gin.Context){
	context.IndentedJSON(http.StatusOK, todos)
}

func createTodo(context *gin.Context){
	var newTodo todo

	if err := context.BindJSON(&newTodo); err != nil {
		return
	}
	todos = append(todos, newTodo)
	context.IndentedJSON(http.StatusCreated, newTodo)
}

func getTodo(context *gin.Context) {
	id := context.Param("id")
	todo, err := getTodoByID(id)

	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": "todo not found"})
		return
	}
	context.IndentedJSON(http.StatusOK, todo)
}

func updateTodo(context *gin.Context) {
	id := context.Param("id")
	var updatedTodo todo

	if err := context.BindJSON(&updatedTodo); err != nil {
		context.IndentedJSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	for i, t := range todos {
		if t.ID == id {
			todos[i].Task = updatedTodo.Task
			todos[i].Completed = updatedTodo.Completed
			context.IndentedJSON(http.StatusOK, todos[i])
			return
		}
	}
	context.IndentedJSON(http.StatusNotFound, gin.H{"message": "todo not found"})
}

func deleteTodo(context *gin.Context) {
	id := context.Param("id")

	for i, t := range todos {
		if t.ID == id {
			todos = append(todos[:i], todos[i+1:]...) 
			context.IndentedJSON(http.StatusOK, gin.H{"message": "todo deleted"})
			return
		}
	}
	context.IndentedJSON(http.StatusNotFound, gin.H{"message": "todo not found"})
}

func getTodoByID(id string) (*todo, error) {
	for i, t := range todos {
		if t.ID == id {
			return &todos[i], nil
		}
	}
	return nil, errors.New("todo not found")
}

func main(){
	router := gin.Default()
	router.GET("/todos", getTodos)
	router.POST("/createTodo", createTodo)
	router.GET("/todos/:id", getTodo)
	router.PATCH("/todos/:id", updateTodo)
	router.DELETE("/todos/:id", deleteTodo)
	router.Run("localhost:9090")
}