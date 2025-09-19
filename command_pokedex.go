package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {

	if len(cfg.pokedex.pokemons) == 0 {
		return errors.New("you have not caught any pokemon")
	}

	fmt.Println("Your Pokedex:")
	for name := range cfg.pokedex.pokemons {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}
