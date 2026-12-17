package main

import "fmt"

func commandPokedex(cfg *config, args []string) error {
	if len(cfg.Pokedex) == 0 {
		fmt.Println("Your pokedex is empty")
		return nil
	}
	result := "Your Pokedex:"
	for _, pokemon := range cfg.Pokedex {
		result += fmt.Sprintf("\n - %s", pokemon.Name)
	}

	fmt.Println(result)
	return nil
}
