package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/KillerBeast69/pokedexcli/internal/pokecache"
)

var global_cache = pokecache.NewCache(5 * time.Minute)

type LocationAreaResp struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaEndpointResp struct {
	PokemonEncounters []struct {
		// Inside each encounter is a "pokemon" object
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	BaseExperience int    `json:"base_experience"`
	Name           string `json:"name"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func get_req(url string) ([]byte, error) {
	if val, found := global_cache.Get(url); found {
		fmt.Println("cache hit")
		return val, nil
	}
	fmt.Println("cache miss, fetching from network")
	res, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("network error: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode > 299 {
		return nil, fmt.Errorf("response failed with status code: %d", res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	global_cache.Add(url, body)

	return body, nil
}

func unmarshal_data(data []byte, v interface{}) error {
	err := json.Unmarshal(data, v)
	if err != nil {
		return err
	}
	return nil
}

func get_location_area(url string) (LocationAreaResp, error) {
	var response_data LocationAreaResp

	res_data, err := get_req(url)
	if err != nil {
		return response_data, err
	}

	err = unmarshal_data(res_data, &response_data)
	if err != nil {
		return response_data, err
	}

	return response_data, nil
}

func get_location_area_endpoint(baseURL string, id string) (LocationAreaEndpointResp, error) {
	var response_data LocationAreaEndpointResp
	url := baseURL + id
	res_data, err := get_req(url)
	if err != nil {
		return response_data, err
	}

	err = unmarshal_data(res_data, &response_data)
	if err != nil {
		return response_data, err
	}

	return response_data, nil
}

func get_pokemon_info(id string) (Pokemon, error) {
	var response_data Pokemon
	url := "https://pokeapi.co/api/v2/pokemon/" + id

	res_data, err := get_req(url)
	if err != nil {
		return response_data, err
	}
	err = unmarshal_data(res_data, &response_data)
	if err != nil {
		return response_data, err
	}

	return response_data, nil
}
