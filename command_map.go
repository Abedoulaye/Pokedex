package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Abedoulaye/Pokedex/pokecache"
)

type response = pokecache.Response

func commandMap(cfg *config, args []string) error {
	var url string
	if cfg.Next == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = cfg.Next
	}

	jsonStuff, ok := cfg.Cache.Get(url)
	if ok {
		cached, ok := jsonStuff.(response)
		if !ok {
			return fmt.Errorf("cache: unexpected type for %s", url)
		}
		var result string

		for _, jsonObj := range cached.Results {
			result += jsonObj.Name + "\n"
		}
		cfg.Next = cached.Next
		cfg.Previous = cached.Previous
		fmt.Println(result)
		return nil
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	client := http.Client{
		Timeout: time.Second * 15,
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected error of status %d", resp.StatusCode)
	}

	var res response
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return err
	}

	cfg.Cache.Add(url, res)

	cfg.Next = res.Next
	cfg.Previous = res.Previous

	var result string

	for _, jsonObj := range res.Results {
		result += jsonObj.Name + "\n"
	}

	fmt.Println(result)

	return nil
}
