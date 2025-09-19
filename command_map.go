package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type mapOutput struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *commandConfig) error {
	if cfg.nextURL == "" {
		return fmt.Errorf("you're on the last page")
	}

	res, err := http.Get(cfg.nextURL)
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
