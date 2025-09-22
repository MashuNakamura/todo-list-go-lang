package main

// impport necessary packages
import (
	"fmt"
	"todo-list/services"
)

// Main func to run the todo list app
func main() {
	// Print Welcome message
	fmt.Println("Welcome to the Todo List App!")
	// Print instruction message
	for {
		fmt.Println("========================================")
		fmt.Println("1. Create Task, 2. Delete Task, 3. Update Status")
		fmt.Println("4. View Tasks, 5. Count Tasks, 6. Exit")
		fmt.Println("========================================")

		// Get user input
		var option int
		fmt.Print("Select an option : ")

		// Scan user input
		fmt.Scanln(&option)

		// Menu Switch case to handle user input
		switch option {
		case 1:
			services.CreateTask()
		case 2:
			services.DeleteTask()
		case 3:
			services.UpdateTask()
		case 4:
			services.ViewTasks()
		case 5:
			services.CountTasks()
		case 6:
			fmt.Println("[INFO] Exiting...")
			return
		// If user input is invalid
		default:
			fmt.Println("[ERROR] Invalid option")
		}
	}
}
