package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// PokemonDetails -
func (c *Client) PokemonDetails(pokemon string) (RespPokemonDetail, error) {
	url := baseURL + "/pokemon/" + pokemon

	if val, ok := c.cache.Get(url); ok {
		pokemonResp := RespPokemonDetail{}
		err := json.Unmarshal(val, &pokemonResp)
		if err != nil {
			return RespPokemonDetail{}, err
		}
		return pokemonResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespPokemonDetail{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespPokemonDetail{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespPokemonDetail{}, err
	}

	pokemonResp := RespPokemonDetail{}
	err = json.Unmarshal(dat, &pokemonResp)
	if err != nil {
		return RespPokemonDetail{}, err
	}

	c.cache.Add(url, dat)
	return pokemonResp, nil
}
