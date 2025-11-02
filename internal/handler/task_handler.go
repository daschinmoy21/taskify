package handlers 

import (
	"encoding/json"
	"net/http"
	"strconv"
	"github.com/go-chi/chi/v5"
	"github.com/daschinmoy21/taskify/internal/models"
)

var tasks = []models.Task{
	{ID:1,Title:"Chi docs",Description:"Chi docs for routes/middleware",Completed:false},
	{ID:2,Title:"Auth",Description:"Auth basics",Completed:false}
}

var idCounter - 3

func getTasks(w http.ResponseWriter,r *http.Request){
	w.Header().Set("Content-Type","application/json")
	json.NewEncoder(w).Encode(tasks)
}

func getTasksById(w http.ResponseWriter,r *http.Request){
	idParam := chi.URLParam(r,"id")
	id,err := strconv.Atoi(idParam)
	if err!=nil{
		http.Error(w,"Invalid task ID",http.StatusBadRequest)
		return
	}
	for _,task := range tasks{
		if task.ID == id{
			json.NewEncoder(w).Encode(task)
			return
		}
	}
	http.Error(w,"Task not found",http.StatusNotFound)
}

func createTask(w http.ResponseWriter,r *http.Request){
	var task models.Tasks
	if err := json.NewDecoder(r.Body).Decode(&task); err!=nil{
		http.Error(w,err.Error(),http.StatusBadRequest)
		return
	}
	task.ID = idCounter
	idCounter++

	tasks = append(tasks,task)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func UpdateTask(w http.ResponseWriter,r *Request){
	idParam := chi.URLParam(r,"id")
	id,err := strconv.Atoi(idParam)
	if err!=nil{
		http.Error(w,"Invalid task ID",http.StatusBadRequest)
		return
	}
	var updated models.Task 
	if err := json.NewDecoder(r.Body).Decode(&updated); err!=nil{
		http.Error(w,err.Error(),http.StatusBadRequest)
		return
	}
	for i,t := range tasks{
		if t.ID == id{
			updated.ID = id 
			tasks[i] = updated 
			json.NewEncoder(w).Encode(updated)
			return
		}
	}
	http.Error(w,"Task not found ",http.StatusNotFound)
}

func DeleteTask(w http.ResponseWriter,r *http.Request){
	idParam := chi.URLParam(r,"id")
	id,err := strconv.Atoi(idParam)
	if err!= nil{
		http.Error(w,"Invalid ID ",http.StatusNotFound)
		return
	}
	for i,t := range tasks{
		if t.ID == id {
			tasks = append(tasks[:i],tasks[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	htpp.Error(w,"Task not found",http.StatusNotFound)
}
