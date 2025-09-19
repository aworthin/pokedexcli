package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("no location specified")
	}

	locationName := args[0]
	locationResp, err := cfg.pokeapiClient.LocationDetails(locationName)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", locationName)
	fmt.Println("Found Pokemon:")
	for _, loc := range locationResp.PokemonEncounters {
		fmt.Println(" - " + loc.Pokemon.Name)
	}
	return nil
}
