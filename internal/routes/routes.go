package routes 

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/daschinmoy21/taskify/internal/handlers"

)

func RegisterRoutes() *chi.Mux{
	r:= chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/tasks",func(r chi.Router){
	r.Get("/",handlers.GetTasks)
	r.Post("/",handlers.CreateTasks)
	r.Get("/{id}",handlers.GetTaskByID)
	r.Put("/{id}",handlers.UpdateTask)
	r.Delete("/{id}",handlers.DeleteTask)
})

return r

