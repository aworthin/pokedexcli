package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// LocationDetails -
func (c *Client) LocationDetails(location string) (RespLocationDetail, error) {
	url := baseURL + "/location-area/" + location

	if val, ok := c.cache.Get(url); ok {
		locationResp := RespLocationDetail{}
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return RespLocationDetail{}, err
		}
		return locationResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocationDetail{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocationDetail{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespLocationDetail{}, err
	}

	locationResp := RespLocationDetail{}
	err = json.Unmarshal(dat, &locationResp)
	if err != nil {
		return RespLocationDetail{}, err
	}

	c.cache.Add(url, dat)
	return locationResp, nil
}
