package main

import (
	"fmt"
	"net/http"
	"sync"
)

var (
	tasks []string
	lock  sync.Mutex
)

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")

	lock.Lock()
	defer lock.Unlock()

	r.ParseForm()
	action := r.FormValue("action")
	task := r.FormValue("task")

	if action == "add" && task != "" {
		tasks = append(tasks, task)
		fmt.Fprintf(w, "Task added: %s<br>", task)
	} else if action == "clear" {
		tasks = []string{}
		fmt.Fprintf(w, "All tasks cleared<br>")
	}

	fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
	<title>Task Reminder App</title>
	<style>
		body {
	font-family: Arial, sans-serif;
	background: linear-gradient(135deg, #667eea, #764ba2);
	display: flex;
	justify-content: center;
	align-items: center;
	height: 100vh;
	margin: 0;
}

.container {
	background: white;
	padding: 25px;
	border-radius: 12px;
	width: 380px;
	box-shadow: 0 10px 25px rgba(0,0,0,0.15);
}

h2 {
	text-align: center;
	color: #333;
	margin-bottom: 20px;
}

input {
	width: 100%;
	padding: 10px;
	margin-bottom: 12px;
	border-radius: 6px;
	border: 1px solid #ccc;
	font-size: 14px;
}

button {
	padding: 10px 12px;
	border: none;
	border-radius: 6px;
	cursor: pointer;
	font-size: 14px;
	margin-right: 5px;
}

.add {
	background-color: #4CAF50;
	color: white;
}

.clear {
	background-color: #e74c3c;
	color: white;
}

.task {
	background: #f1f3f6;
	padding: 8px;
	margin-top: 8px;
	border-radius: 6px;
	font-size: 14px;
}
	</style>
</head>
<body>
	<div class="container">
		<h2>📝 Task Reminder</h2>
`)
	for i, t := range tasks {
		fmt.Fprintf(w, "<div class='task'>%d. %s</div>", i+1, t)
	}

	fmt.Fprintf(w, `
		<form method="POST">
			<input name="task" placeholder="Enter task"/>
			<button type="submit" name="action" value="add">Add Task</button>
			<button type="submit" name="action" value="clear">Clear Tasks</button>
		</form>
	`)
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
