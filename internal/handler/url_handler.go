package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"url-shortner/internal/service"
	"url-shortner/storage"
)

func CreateShortUrlHandler(w http.ResponseWriter, r *http.Request) {

	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	shortUrl := service.CreateShortURl(data.URL)

	response := struct {
		ShortUrl string `json:"short_url"`
	}{ShortUrl: shortUrl}

	w.Header().Set("Content-Type", "application/josn")
	json.NewEncoder(w).Encode(response)

	fmt.Println(shortUrl)
}

func RedirectOriginalHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Path[len("/redirect/"):]

	url, err := storage.GetUrl(id)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusNotFound)
		fmt.Println("url not found")
	}

	http.Redirect(w, r, url.OriginalUrl, http.StatusFound)

}
