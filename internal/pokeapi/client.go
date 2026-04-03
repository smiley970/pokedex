package pokeapi 

import (
    "net/http"
    "time"
    "github.com/smiley/pokedexcli/internal/pokecache"
)
type Client struct {
    cache      pokecache.Cache
    httpClient http.Client
}

func NewClient(interval time.Duration) Client {
    return Client{
        cache:      *pokecache.NewCache(interval),
        httpClient: http.Client{},
    }
}


