package pokeapi

import (
	"net/http"
	"time"

	pokecache "github.com/william-jce/pokedex/internal/pokecache"
)

const baseURL = "https://pokeapi.co/api/v2"

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func NewClient(timeout time.Duration, cache *pokecache.Cache) Client {
	return Client{
		httpClient: http.Client{Timeout: timeout},
		cache:      cache,
	}
}
