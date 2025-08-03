package storage

import (
	"errors"
	"url-shortner/internal/model"
)

var UrlDB = make(map[string]model.UrlData)

func GetUrl(id string) (model.UrlData, error) {

	url, ok := UrlDB[id]

	if !ok {
		return model.UrlData{}, errors.New("URL not found")
	}

	return url, nil
}
