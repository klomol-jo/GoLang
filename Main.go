package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type Task struct {
	ID   int
	Name string
}

var tasks []Task
var idCounter = 1

func homePage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Parse(`
	<!DOCTYPE html>
	<html>
	<head>
		<title>Student Task Manager</title>

		<style>
			body {
				font-family: Arial, sans-serif;
				background-color: #f4f4f4;
				display: flex;
				justify-content: center;
				padding-top: 50px;
			}

			.container {
				background: white;
				padding: 25px;
				width: 400px;
				border-radius: 10px;
				box-shadow: 0 0 10px rgba(0,0,0,0.1);
			}

			h1 {
				text-align: center;
				color: #333;
			}

			form {
				display: flex;
				gap: 10px;
				margin-bottom: 20px;
			}

			input[type="text"] {
				flex: 1;
				padding: 10px;
				border: 1px solid #ccc;
				border-radius: 5px;
			}

			button {
				background-color: #4CAF50;
				color: white;
				border: none;
				padding: 10px 15px;
				border-radius: 5px;
				cursor: pointer;
			}

			button:hover {
				background-color: #45a049;
			}

			ul {
				list-style: none;
				padding: 0;
			}

			li {
				background: #f9f9f9;
				padding: 10px;
				margin-bottom: 10px;
				border-radius: 5px;
				display: flex;
				justify-content: space-between;
				align-items: center;
			}

			a {
				text-decoration: none;
				color: red;
				font-size: 14px;
			}

			a:hover {
				text-decoration: underline;
			}

			.empty {
				text-align: center;
				color: gray;
			}
		</style>
	</head>

	<body>
		<div class="container">
			<h1>Student Task Manager</h1>

			<form action="/add" method="POST">
				<input type="text" name="task" placeholder="Enter task" required>
				<button type="submit">Add</button>
			</form>

			<ul>
				{{range .}}
					<li>
						<span>{{.Name}}</span>
						<a href="/delete?id={{.ID}}">Delete</a>
					</li>
				{{else}}
					<p class="empty">No tasks available.</p>
				{{end}}
			</ul>
		</div>
	</body>
	</html>
	`))

	tmpl.Execute(w, tasks)
}

func addTask(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		taskName := r.FormValue("task")

		newTask := Task{
			ID:   idCounter,
			Name: taskName,
		}

		tasks = append(tasks, newTask)
		idCounter++
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			break
		}
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	http.HandleFunc("/", homePage)
	http.HandleFunc("/add", addTask)
	http.HandleFunc("/delete", deleteTask)

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}