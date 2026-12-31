package main

import (
	"github.com/Paul-the-magnificient/Pokedex/internal/pokeapi"
)

type config struct {
	pokeapiClient pokeapi.Client
	nextLocationAreaURL 	*string
	previousLocationAreaURL *string
}

func main() {
	cfg := config {
		pokeapiClient: pokeapi.NewClient(),
	}

	startRepl(&cfg)
}
