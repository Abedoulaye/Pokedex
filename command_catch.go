package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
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

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("'catch' requires a pokemon name")
	} else if len(args) > 1 {
		return fmt.Errorf("can only catch one pokemon at once")
	}
	pokemon := strings.ToLower(args[0])
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", pokemon)

	jsonStuff, ok := cfg.Cache.Get(url)
	if ok {
		cached, ok := jsonStuff.(Pokemon)
		if !ok {
			return fmt.Errorf("cache: unexpected type of %s", url)
		}
		fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
		caughtOrNot := catchPokemon(cached.BaseExperience)
		if caughtOrNot {
			cfg.Pokedex[pokemon] = cached
			fmt.Printf("%s was caught!\n", pokemon)
			return nil
		} else {
			fmt.Printf("%s escaped!\n", pokemon)
			return nil
		}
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
		fmt.Println("Error occured, you may have mispelled the name of the pokemon or it may not exist or some other error occured")
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected error of status %d", resp.StatusCode)
	}

	var pokemonData Pokemon
	if err := json.NewDecoder(resp.Body).Decode(&pokemonData); err != nil {
		return err
	}
	cfg.Cache.Add(url, pokemonData)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	caughtOrNot := catchPokemon(pokemonData.BaseExperience)
	if caughtOrNot {
		cfg.Pokedex[pokemon] = pokemonData
		fmt.Printf("%s was caught!\n", pokemon)
	} else {
		fmt.Printf("%s escaped!\n", pokemon)
	}
	return nil
}

func catchPokemon(baseExperience int) bool {
	if baseExperience == 0 {
		baseExperience = 1
	}
	var T float64 = 60 / float64(baseExperience)
	if rand.Float64() < T {
		return true
	} else {
		return false
	}
}
