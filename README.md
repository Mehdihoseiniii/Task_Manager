# 📝 Task Manager

A simple **Task Manager App** built with **Go (Gin framework)** for the backend and a lightweight **HTML/CSS/JavaScript frontend**.  
You can add, mark as done/undone, set priority, set due dates, and delete tasks.  
All tasks are stored locally in a JSON file (`tasks.json`).

---

## ✨ Features

- ✅ Add new tasks with title, priority, and due date  
- 🔄 Mark tasks as **done / undone**  
- 🗑️ Delete tasks  
- ⭐ Task priority levels (1 = High, 3 = Low)  
- 💾 Data persistence using `tasks.json`  
- 🎨 Clean, responsive UI with modern CSS  

---

## 📂 Project Structure

## 🚀 Getting Started

### Prerequisites
- [Go 1.20+](https://go.dev/dl/)
- Git

### Run Locally
1. Clone the repository:
   ```bash
   git clone https://github.com/your-username/task-manager.git
   cd task-manager
2- Install dependencies:

```go
go mod tidy
```
3- Start the server:

```go
go run main.go
```
4- Open in browser:
```go
http://localhost:8080
```
🔗 API Endpoints
Method	Endpoint	Description

GET	/api/tasks	Fetch all tasks

POST	/api/tasks	Create a new task

PUT	/api/tasks/:id	Update a task

DELETE	/api/tasks/:id	Delete a task




📸 Screenshot:
![Demo](s1.png)
![Demo](s2.png)





📜 License

This project is licensed under the MIT License – feel free to use and modify.


💡 Future Improvements

User authentication (multi-user support)

Tagging and filtering tasks

SQLite/Postgres support instead of JSON



⭐ If you like this project, give it a star on GitHub!






