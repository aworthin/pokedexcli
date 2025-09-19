package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("no pokemon specified")
	}

	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemonResp, err := cfg.pokeapiClient.PokemonDetails(pokemonName)
	if err != nil {
		return err
	}

	randomNumber := rand.IntN(pokemonResp.BaseExperience)

	if randomNumber > pokemonResp.BaseExperience/2 {
		fmt.Printf("%s was caught!\n", pokemonName)
		fmt.Println("You may now inspect it with the inspect command.")
		cfg.pokedex.pokemons[pokemonName] = pokemonResp
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}

	return nil
}
