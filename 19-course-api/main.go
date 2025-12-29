package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/saharansameer/go/controller"
)

func main() {
	fmt.Println("Course API in Golang ")

	// router
	r := mux.NewRouter()

	// GET routes
	r.HandleFunc("/", controller.ServeHome).Methods("GET")

	r.HandleFunc("/course", controller.GetCourses).Methods("GET")

	r.HandleFunc("/course/{id}", controller.GetCourseById).Methods("GET")

	// POST routes
	r.HandleFunc("/course/new", controller.CreateCourse).Methods("POST")

	// PUT routes
	r.HandleFunc("/course/{id}", controller.UpdateCourseById).Methods("PUT")

	// DELETE routes
	r.HandleFunc("/course/{id}", controller.DeleteCourseById).Methods("DELETE")

	// listen to a port
	log.Fatal(http.ListenAndServe(":4000", r))
}