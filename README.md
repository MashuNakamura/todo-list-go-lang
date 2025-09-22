# Todo List (Terminal Apps) using Go

A simple command-line todo list application written in Go. Manage your tasks efficiently from your terminal with an intuitive menu-driven interface.

---

## 🚀 Features

- **Add Tasks** – Quickly create new todos.
- **Delete Tasks** – Remove completed or unwanted tasks.
- **Update Tasks** – Edit or mark tasks as done.
- **View Tasks** – See all your current tasks at a glance.
- **Task Count** – Instantly view how many tasks you have.

---

## 🗂️ Project Structure

```
todo-list-go-lang/
├── main.go            # Entry point; runs the main menu and app loop
├── go.mod             # Go module file
│
├── models/
│   └── task.go        # Defines Task struct (ID, Title, Done)
│
└── services/
    ├── task_service.go  # Task logic: create, delete, update, view, count
    └── helper.go        # Helper functions (e.g., handle empty task list)
```

---

## 🏁 Getting Started

1. **Clone the Repository**
   ```bash
   git clone https://github.com/MashuNakamura/todo-list-go-lang.git
   cd todo-list-go-lang
   ```

2. **Build the Application**
   ```bash
   go build .
   ```

3. **Run the Application**
   ```bash
   go run .
   ```
   or run the compiled binary:
   ```bash
   ./todo-list-go-lang
   ```

---

## 🔄 Updating

If you see an update or make changes, simply rebuild the app:
```bash
go build -o todo-list
```

---

## 🤝 Contributing

- Federico Matthew Pratama – UKDC

---