package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

var tasks []string

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("index.html"))
		tmpl.Execute(w, tasks)
	})

	http.HandleFunc("/add-task", func(w http.ResponseWriter, r *http.Request) {
		newTask := r.FormValue("task")
		if newTask != "" {
			// Prevent exact duplicates from being added back-to-back
			if len(tasks) > 0 && tasks[len(tasks)-1] == newTask {
				return
			}
			tasks = append(tasks, newTask)
			fmt.Fprintf(w, "<li>%s <button class='del-btn' onclick='deleteTask(%d, this)'>x</button></li>", newTask, len(tasks)-1)

		}
	})

	// NEW: The Delete Handler
	http.HandleFunc("/delete-task", func(w http.ResponseWriter, r *http.Request) {
		indexStr := r.URL.Query().Get("index")
		i, _ := strconv.Atoi(indexStr)

		if i >= 0 && i < len(tasks) {
			tasks = append(tasks[:i], tasks[i+1:]...) // This is the Go way to remove an item from a slice
			w.WriteHeader(http.StatusOK)
		}
	})

	fmt.Println("Running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// The code above creates and starts a server.
