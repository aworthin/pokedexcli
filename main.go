package main

import (
	"time"

	"github.com/aworthin/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		pokeapiClient: pokeClient,
		pokedex: PokeDex{
			pokemons: make(map[string]pokeapi.RespPokemonDetail),
		},
	}

	startRepl(cfg)
}
