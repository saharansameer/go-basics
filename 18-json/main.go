package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"courseName"` // these are called alias field
	Price    int 
	Platform string
	Tags     []string `json:"tags,omitempty"` // null or nil values won't show up 
	Password string `json:"-"` // - hides it in the json
}

func main() {

	courses := []course{
		{"JavaScript Essentials", 799, "Udemy", []string{"javasript"}, "hello1234"},
		{"React Core Concepts", 1599, "Coursera", []string{"react"}, "hello1234"},
		{"Next.js Mastery Course", 1199, "Scaler", nil, "hello1234"},
	}

	// package the above corses as JSON data
	finalJson, err := json.MarshalIndent(courses, "", "\t")

	if err != nil {
		panic(err)
	}

	fmt.Printf("%s\n", finalJson) // same as: fmt.Println(string(finalJson))

	DecodeJson()

}


func DecodeJson() {

	jsonData := []byte(`    
	{
	"courseName": "JavaScript Essentials",
	"Price": 799,
	"Platform": "Udemy",
	"tags": ["javasript"]
    }
	`)

	// method 1
	var theCourse course 

	isValid := json.Valid(jsonData)

	if isValid {
		fmt.Println("JSON Validated")
		json.Unmarshal(jsonData, &theCourse)
		fmt.Printf("%#v\n", theCourse)
	} else {
		fmt.Println("JSON Invalid")
	}

	// method 2
	var theCourseData map[string]interface{}
	json.Unmarshal(jsonData, &theCourseData)
	fmt.Printf("%#v\n", theCourseData)

}