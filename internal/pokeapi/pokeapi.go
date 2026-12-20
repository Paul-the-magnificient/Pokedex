package pokeapi

import (
	"net/http"
	"time"
)

const baseURL = "https://pokeapi.co/api/v1"

type Client struct{
	httpClient http.Client
}

func NewClient() Client {
	return Client {
	httpClient: http.Client{
		Timeout: time.Minute,
		},
	}
}


