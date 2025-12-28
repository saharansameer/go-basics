package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const myurl = "https://api.freeapi.app/api/v1/public/quotes/quote/random"

func main() {
	fmt.Println("Web Requests in Golang")

	resp, err := http.Get(myurl)
	
	if err != nil {panic(err)}
	defer resp.Body.Close() // need to close connection manually

	fmt.Printf("Type: %T \n", resp)

	// Method 1
	bytes, _ := io.ReadAll(resp.Body)
	fmt.Println(string(bytes))

	// Method 2
	var jsonResp map[string]any
	json.NewDecoder(resp.Body).Decode(&jsonResp)
	fmt.Println(jsonResp)

	

}

// URL package
func myUrl() {
	fmt.Println("URLs in Golang")

	res, _ := url.Parse("https://google.com/search?query=nice")

	fmt.Println(res.Scheme)
	fmt.Println(res.Host)
	fmt.Println(res.Path)
	fmt.Println(res.RawQuery)
	fmt.Println(res.Port())
}