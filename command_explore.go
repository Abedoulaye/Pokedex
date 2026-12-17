package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// you can leave it certain keys if you're not going to use them
type CityResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("explore requires a location area name")
	} 
	name := args[0]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", name)
	jsonStuff, ok := cfg.Cache.Get(url)
	if ok {
		cached, ok := jsonStuff.(CityResponse)
		if !ok {
			return fmt.Errorf("cache: unexpected type of %s", url)
		}
		result := "Here are a list of all the Pokemon in this area: "
		for _, wantedStruct := range cached.PokemonEncounters {
			result += "\n" + wantedStruct.Pokemon.Name
		}

		fmt.Println(result)
		return nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	client := http.Client{
		Timeout: 15 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected error of status %d", resp.StatusCode)
	}

	var cityResponse CityResponse
	if err := json.NewDecoder(resp.Body).Decode(&cityResponse); err != nil {
		return err
	}

	cfg.Cache.Add(url, cityResponse)

	result := "Here are a list of all the Pokemon in this area: "
	for _, wantedStruct := range cityResponse.PokemonEncounters {
		result += "\n" + wantedStruct.Pokemon.Name
	}

	fmt.Println(result)

	return nil
}
