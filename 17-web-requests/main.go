package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const baseUrl string = "http://localhost:4000"

func main() {

	Get(baseUrl + "/get")

	Post(baseUrl + "/post")

	PostForm(baseUrl + "/postform")
}

// GET
func Get(myUrl string) {
	res, err := http.Get(myUrl)

	if err != nil {panic(err)}
	defer res.Body.Close()

	fmt.Println("Status Code:", res.StatusCode)

	content, _ := io.ReadAll(res.Body)

	fmt.Println("GET ", string(content))
}

// POST
func Post(myUrl string) {
	body := strings.NewReader(`
	{
		"status":200,
		"message":"Hello Post",
		"course":"Golang Tutorial",
		"price":899
	}`)	

	res, err := http.Post(myUrl, "application/json", body)

	if err != nil {panic(err)}
	defer res.Body.Close()

	content,_ := io.ReadAll(res.Body)
	fmt.Println("POST ", string(content))
}

// POST Form
func PostForm(myUrl string) {

	data := url.Values{}

	data.Add("firstname", "ranga")
	data.Add("lastname", "don")
	data.Add("email", "ranga@go.dev")

	res, err := http.PostForm(myUrl, data)

	if err != nil {panic(err)}
	defer res.Body.Close()

	content, _ := io.ReadAll(res.Body)

	fmt.Println("POST FORM ", string(content))


}







