package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("hello , Go standard library")

	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		fmt.Println("Error", err)
		return
	}
	defer resp.Body.Close()

	var a int = 78
	var b float64 = 4.67

	fmt.Println("Http response status ", resp.Status)
	fmt.Println(a)
	fmt.Println(b)
}
