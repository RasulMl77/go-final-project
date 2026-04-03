package api

import "net/http"

func Init() {
	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/signin", signInHandler)

	http.HandleFunc("/api/task", auth(taskHandler))           // POST/GET/PUT/DELETE
	http.HandleFunc("/api/task/done", auth(taskDoneHandler))  // POST
	http.HandleFunc("/api/tasks", auth(tasksHandler))         // GET
}
