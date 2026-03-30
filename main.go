package main

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin" // Press Ctrl + C in the terminal to restart to the process of using RESTAPI
)

type todo struct {
	ID        string `json:"id"`
	Item      string `json:"item"`
	Completed bool   `json:"completed"`
}

var todos = []todo{
	{ID: "1", Item: "Clean Room", Completed: false},
	{ID: "2", Item: "Read book", Completed: false},
	{ID: "3", Item: "Record video", Completed: false},
}

// Get all the information - GET Request
func getTodos(context *gin.Context) {
	context.IndentedJSON(http.StatusOK, todos) // Marshal process --> Convert struct to JSON
}

// Add the information - POST Request
func addToDo(context *gin.Context) {
	var newToDo todo

	if err := context.BindJSON(&newToDo); err != nil { // Unmarshal process --> Convert JSON to struct to append
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todos = append(todos, newToDo)

	context.IndentedJSON(http.StatusCreated, newToDo) // Marshal process --> Convert struct to JSON to send request
}

// Get specific information based on ID - GET request
func getToDoById(id string) (*todo, error) {
	for i, t := range todos {
		if t.ID == id {
			return &todos[i], nil
		}
	}
	return nil, errors.New("todo not found")
}

func getToDo(context *gin.Context) {
	id := context.Param("id")
	t, err := getToDoById(id)

	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	context.IndentedJSON(http.StatusOK, t)
}

// Switch the "Completed" variable to the opposite boolean - PATCH request
func toggleTodoStatus(context *gin.Context) {
	id := context.Param("id")
	t, err := getToDoById(id)

	if err != nil {
		context.IndentedJSON(http.StatusNotFound, gin.H{"message": "Message not found"})
		return
	}
	t.Completed = !t.Completed
	context.IndentedJSON(http.StatusOK, t)
}

// Delete an item in todos list - DELETE Request
func deleteTodo(context *gin.Context) {
	id := context.Param("id")

	for i, t := range todos {
		if t.ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			context.Status(http.StatusNoContent)
			return
		}
	}

	context.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
}

// Main function
func main() {
	router := gin.Default()
	router.GET("/todos", getTodos)
	router.GET("/todos/:id", getToDo) // Use ":id" to be dynamic for the func getToDo to work !
	router.PATCH("/todos/:id", toggleTodoStatus)
	router.POST("/todos", addToDo)
	router.DELETE("/todos/:id", deleteTodo)
	router.Run("localhost:8080")
}
