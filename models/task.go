package models

// Small struct name need contructor to be exported outside the package, because if not it will be unaccessible to other package (unable call unexported)
// type Task struct {
// 	task_id     int    // ID of the task as primary key integer
// 	task_title  string // Title of the task as string
// 	task_status bool   // Status of the task as boolean
// }

// func newTask(id int, title string, status bool) Task {
// 	return Task{
// 		task_id:     id,
// 		task_title:  title,
// 		task_status: status,
// 	}
// }

// Big struct name can be exported outside the package without constructor, so i prefer using this because simpler and clean :skull:
type Task struct {
	ID    int    // ID of the task as primary key integer
	Title string // Title of the task as string
	Done  string // Status of the task as boolean
}
