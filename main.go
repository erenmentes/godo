package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type TodoRepository interface {
	GetAll() ([]TodoItem, error)
	GetSpecificTodo(TodoId int32) (*TodoItem, error)
	AddTodo(TodoItem) (string, error)
	RemoveTodo(TodoId int32) ([]TodoItem, error)
}

type TodoItem struct {
	ID          int32  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TodoList struct {
	Items []TodoItem
}

func (tl *TodoList) GetAll() ([]TodoItem, error) {
	todos, readErr := os.ReadFile("todos.json")

	if readErr != nil {
		if os.IsNotExist(readErr) {
			return []TodoItem{}, nil
		}
	}

	var items []TodoItem

	json.Unmarshal(todos, &items)
	fmt.Println("All Todos : ", items)
	return items, nil
}

func (tl *TodoList) GetSpecificTodo(TodoId int32) (*TodoItem, error) {
	todos, readErr := os.ReadFile("todos.json")

	if readErr != nil {
		return nil, errors.New("Something went wrong.")
	}

	var items []TodoItem

	var todo *TodoItem

	json.Unmarshal(todos, &items)

	for i := 0; i < len(items); i++ {
		if items[i].ID == TodoId {
			todo = &items[i]
		}
	}

	if todo == nil {
		return nil, errors.New("Todo not found.")
	}

	return todo, nil
}

func (tl *TodoList) AddTodo(todoItem TodoItem) (string, error) {
	currentTodoList, getErr := tl.GetAll()

	if getErr != nil {
		return "", errors.New("Something went wrong.")
	}

	newList := append(currentTodoList, todoItem)

	marshalNewList, err := json.Marshal(newList)

	if err != nil {
		return "", errors.New("Something went wrong.")
	}

	if err := os.WriteFile("todos.json", marshalNewList, 0644); err != nil {
		return "", errors.New("Can not write file.")
	}

	return "Todo added successfully!", nil
}

func (tl *TodoList) RemoveTodo(todoId int32) ([]TodoItem, error) {
	todos, readErr := os.ReadFile("todos.json")

	if readErr != nil {
		return nil, errors.New("Something went wrong.")
	}

	var todoItems []TodoItem

	var newTodoList []TodoItem

	var isFound bool

	json.Unmarshal(todos, &todoItems)

	for i := 0; i < len(todoItems); i++ {
		if todoItems[i].ID != todoId {
			newTodoList = append(newTodoList, todoItems[i])
		} else {
			isFound = true
			continue
		}
	}

	marshalNewTodoList, error := json.Marshal(newTodoList)

	if error != nil {
		return nil, errors.New("Something went wrong.")
	}

	os.WriteFile("todos.json", marshalNewTodoList, 0644)

	if !isFound {
		return nil, errors.New("Todo not found.")
	}

	return newTodoList, nil
}

func main() {
	fmt.Println("sa")
}
