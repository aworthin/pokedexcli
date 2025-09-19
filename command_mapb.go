package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func commandMapB(cfg *commandConfig) error {
	fmt.Println(cfg.previousURL)
	if cfg.previousURL == "" {
		return fmt.Errorf("you're on the first page")
	}

	res, err := http.Get(cfg.previousURL)
	if err != nil {
		return err
	}

	defer res.Body.Close()

	var pokeMap mapOutput
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&pokeMap)
	if err != nil {
		return err
	}

	if res.StatusCode > 209 {
		return fmt.Errorf("response failed with status code: %d", res.StatusCode)
	}

	cfg.nextURL = pokeMap.Next
	cfg.previousURL = pokeMap.Previous

	for _, result := range pokeMap.Results {
		fmt.Println(result.Name)
	}

	return nil
}
