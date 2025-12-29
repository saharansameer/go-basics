package controller

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/saharansameer/go/db"
	"github.com/saharansameer/go/utils"
)

func ServeHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Welcome to Golang API</h1>"))
}

func GetCourses(w http.ResponseWriter, r *http.Request) { 
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(utils.Response{Success: true, Message: "Courses Fetched", Data: db.Courses})
}

func GetCourseById(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	w.Header().Set("Content-Type", "application/json")

	for _, course := range db.Courses {
		if course.Id == params["id"] {
			json.NewEncoder(w).Encode(utils.Response{Success: true, Message: "Course Fetched", Data: course})
			return
		}
	}

	json.NewEncoder(w).Encode(utils.Response{Success: false, Message: "Invalid course id or course does not exist"})
}

func CreateCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// check if body is valid
	if r.Body == nil {
		json.NewEncoder(w).Encode(utils.Response{Success: false, Message: "Please enter valid course details"})
	}

	// convert body to json
	var course db.CourseModel
	json.NewDecoder(r.Body).Decode(&course)

	// validate course details
	if !course.IsValid() {
		json.NewEncoder(w).Encode(utils.Response{Success: false, Message: "Missing required fields, Please enter complete course details"})
		return
	}

	// add course to db
	course.Id = strconv.FormatInt(time.Now().UnixMicro(), 10)
	db.Courses = append(db.Courses, course)

	// send response
	json.NewEncoder(w).Encode(utils.Response{Success: true, Message: "New Course Addedd Successfully", Data: course})

}

func UpdateCourseById(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	w.Header().Set("Content-Type", "application/json")

	// validate body
	if r.Body == nil {
		json.NewEncoder(w).Encode(utils.Response{Success: false, Message: "Please enter valid course details"})
		return
	}

	for idx, course := range db.Courses {
		if course.Id == params["id"] {
			var newCourseDetails db.CourseModel

			// extract new details for course
			json.NewDecoder(r.Body).Decode(&newCourseDetails)
			newCourseDetails.Id = params["id"]

			// validate course details
			if !newCourseDetails.IsValid() {
				json.NewEncoder(w).Encode(utils.Response{Success: false, Message: "Missing required fields, Please enter complete course details"})
				return
			}

			// update course with new details
			db.Courses[idx] = newCourseDetails

			json.NewEncoder(w).Encode(utils.Response{Success: true, Message: "Course Details Updated", Data: newCourseDetails})

			return
		}
	}

	json.NewEncoder(w).Encode(utils.Response{Success: false, Message: "Invalid course id or course does not exist"})

}

func DeleteCourseById(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	w.Header().Set("Content-Type", "application/json")

	// check course id
	if params["id"] == "" {
		json.NewEncoder(w).Encode(utils.Response{Success: false, Message: "Course Id is missing"})
	}

	for idx, course := range db.Courses {
		if course.Id == params["id"] {
			// remove course
			db.Courses = append(db.Courses[:idx], db.Courses[idx+1:]...)

			json.NewEncoder(w).Encode(utils.Response{Success: true, Message: "Course Deleted Successfully"})

			return
		}
	}

	json.NewEncoder(w).Encode(utils.Response{Success: false, Message: "Invalid course id or course does not exist"})
}