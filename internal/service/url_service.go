package service

import (
	"crypto/md5"
	"encoding/hex"
	"time"
	"url-shortner/internal/model"
	"url-shortner/storage"
)

func generateShortURl(OriginalUrl string) string {
	hasher := md5.New()
	hasher.Write([]byte(OriginalUrl))

	data := hasher.Sum(nil)

	hash := hex.EncodeToString(data)

	return hash[:8]

}

func CreateShortURl(OriginalUrl string) string {

	shortUrl := generateShortURl(OriginalUrl)

	id := shortUrl
	storage.UrlDB[id] = model.UrlData{
		ID:          id,
		OriginalUrl: OriginalUrl,
		ShortURl:    shortUrl,
		CreatedAt:   time.Now(),
	}

	return shortUrl

}
