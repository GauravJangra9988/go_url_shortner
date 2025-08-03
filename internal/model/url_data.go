package model

import "time"

type UrlData struct {
	ID          string    `json:"id"`
	OriginalUrl string    `json:"original_url"`
	ShortURl    string    `json:"short_url"`
	CreatedAt   time.Time `json:"create_at"`
}
