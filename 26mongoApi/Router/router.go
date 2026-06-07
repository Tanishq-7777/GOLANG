package router

import (
	"github.com/Tanishq-7777/mongoApi/controller"
	"github.com/go-chi/chi/v5"
)

func Router() chi.Router {
	r := chi.NewRouter()
	r.Get("/allMovies",controller.GetMyAllMovies)
	r.Post("/insertOne",controller.CrteateMovie)
	r.Put("/markedWatched/{id}",controller.MarkWatched)
	r.Delete("/deleteOne/{id}",controller.DeleteOneMovie)
	r.Delete("/deleteAll",controller.DeleteAllMovie)
	return r
	
}