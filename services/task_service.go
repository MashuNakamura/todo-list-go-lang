package services

// impport necessary packages
import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"todo-list/models"
)

// Using bufio to get the string from user input (terminal)
var reader = bufio.NewReader(os.Stdin)

// Create some dummy array of Task struct
var task_list []models.Task

// Func to create new task
func CreateTask() {
	// Create variable to store new task title
	var new_task string

	// Input new task title from user
	// Using Short variable declaration operator reader to get the user input (terminal)
	// reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter new task title : ")
	new_task, err := reader.ReadString('\n')

	// Error handling for user input
	if err != nil {
		fmt.Println("[ERROR] Invalid input :", err)
		return
	}

	// Create new task with incremented ID and default status as false
	// This struct that going to sended to the task list based the previous models that already created
	// Using Short variable declaration operator send_task to add new task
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
	if !HelperCheck() {
		return
	}

	// Create variable to store task ID to be deleted
	var delete_id int

	// Input task ID to be deleted from user
	fmt.Print("Enter task ID to be deleted : ")
	_, err := fmt.Scanln(&delete_id)

	// Error handling for user input
	if err != nil {
		fmt.Println("[ERROR] Invalid input :", err)
		return
	}

	// Loop to find the task by ID and delete it from the task list
	for i, task := range task_list {
		if task.ID == delete_id {
			// Delete the task from the task list using append and slicing method
			// Get all left side task [:i] and right side task [i+1:] and append them to be a new task list without the deleted task by using ...
			task_list = append(task_list[:i], task_list[i+1:]...)
			fmt.Println("========================================")
			fmt.Printf("[INFO] Task %s deleted\n", task.Title)

			// Readjust the Number of ID
			for j := range task_list {
				task_list[j].ID = j + 1
			}
			return
		}
	}
	// If task ID not found, print error message
	fmt.Printf("[ERROR] Task ID %d not found\n", delete_id)
}

// Func to update a task by ID (example mark as done)
func UpdateTask() {
	// Check if there are no tasks in the task list
	if !HelperCheck() {
		return
	}

	// Create variable to store task ID to be updated
	var update_id int

	// Input task ID to be updated from user
	fmt.Print("Enter task ID to be marked as done : ")
	_, err := fmt.Scanln(&update_id)

	// Error handling for user input
	if err != nil {
		fmt.Println("[ERROR] Invalid input :", err)
		return
	}

	// Loop to find the task by ID and update its status to true or can be toggled to false
	for i, task := range task_list {
		if task.ID == update_id {
			// if elif method
			// if task_list[i].Done == "❌" {
			// 	task_list[i].Done = "✅"
			// 	fmt.Println("========================================")
			// 	fmt.Printf("[INFO] Task %s marked as done\n", task.Title)
			// 	return
			// } else if task_list[i].Done == "✅" {
			// 	task_list[i].Done = "❌"
			// 	fmt.Println("========================================")
			// 	fmt.Printf("[INFO] Task %s marked as not done\n", task.Title)
			// 	return
			// }
			// Case method -> prefer this more clean
			switch task_list[i].Done {
			case "❌":
				task_list[i].Done = "✅"
				fmt.Println("========================================")
				fmt.Printf("[INFO] Task %s marked as done\n", task.Title)
				return
			case "✅":
				task_list[i].Done = "❌"
				fmt.Println("========================================")
				fmt.Printf("[INFO] Task %s marked as not done\n", task.Title)
				return
			}
		}
	}

	// If task ID not found, print error message
	fmt.Printf("[ERROR] Task ID %d not found\n", update_id)
}

// func to view all tasks
func ViewTasks() {
	// Check if there are no tasks in the task list
	if !HelperCheck() {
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
	// Check if there are no tasks in the task list
	if !HelperCheck() {
		return
	}

	// Print the total number of tasks
	fmt.Printf("[INFO] Total tasks : %d\n", len(task_list))
}

func HelperCheck() bool {
	// Count the number of tasks in the task list, if zero print no tasks available
	if len(task_list) == 0 {
		fmt.Println("[INFO] No tasks available.")
		return false
	}
	return true
}
