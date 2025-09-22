package services

// impport necessary packages
import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"todo-list/models"
)

// Create some dummy array of Task struct
var task_list []models.Task

// Func to create new task
func CreateTask() {
	// Create variable to store new task title
	var new_task string

	// Input new task title from user
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter new task title : ")
	new_task, err := reader.ReadString('\n')

	// Error handling for user input
	if err != nil {
		fmt.Println("[ERROR] Invalid input :", err)
		return
	}

	// Create new task with incremented ID and default status as false
	// This struct that going to sended to the task list based the previous models that already created
	send_task := models.Task{
		ID:    len(task_list) + 1,          // ID auto increment
		Title: strings.TrimSpace(new_task), // Title from user input
		Done:  "❌",                         // Default status as false
	}

	// Append new task to task list
	task_list = append(task_list, send_task)

	// Print the created task
	fmt.Println("========================================")
	fmt.Println("[INFO] Creating task :", send_task.Title)
}

// Func to delete a task by ID
func DeleteTask() {
	fmt.Println(("Work in progress"))
}

// Func to update a task by ID (example mark as done)
func UpdateTask() {
	fmt.Println(("Work in progress"))
}

// func to view all tasks
func ViewTasks() {
	// Count the number of tasks in the task list, if zero print no tasks available
	if len(task_list) == 0 {
		fmt.Println("[INFO] No tasks available.")
		return
	}

	// Visualisation of the task list
	fmt.Println("[INFO] Task List:")
	fmt.Println("========================================")
	fmt.Println("No, Title, Status")
	fmt.Println("========================================")

	// Loop to get all the tasks in the task list
	for _, task := range task_list {
		fmt.Printf("%d. %s %s\n", task.ID, task.Title, task.Done)
	}
}

func CountTasks() {
	// Count the number of tasks in the task list, if zero print no tasks available
	if len(task_list) == 0 {
		fmt.Println("[INFO] No tasks available.")
		return
	}

	// Print the total number of tasks
	fmt.Printf("[INFO] Total tasks : %d\n", len(task_list))
}
