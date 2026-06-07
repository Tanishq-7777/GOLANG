package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	fmt.Println("Here i will learn MOD in Golang")
	greeter()
	r := chi.NewRouter()
	r.Get("/",serveHome)

	log.Fatal(http.ListenAndServe(":9999",r))
}

func greeter(){
	fmt.Println("Hey today i will learn mod in golang.")
}

func serveHome(w http.ResponseWriter,r *http.Request){
	w.Write([]byte("<h1>Hey in this i have first time designed my own server in GoLang "))
}