package main

import (
	"fmt"
	"net/http"
	"url-shortner/internal/handler"
)

func main() {

	fmt.Println("server starting.....")

	http.HandleFunc("/createUrl", handler.CreateShortUrlHandler)
	http.HandleFunc("/redirect/", handler.RedirectOriginalHandler)

	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("error", err)
	}
}
