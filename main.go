package main

import (
	"time"

	"github.com/Abedoulaye/Pokedex/pokecache"
)

func main() {
	cfg := &config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays how to use the Pokedex",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "displays the names of 20 location areas in the Pokemon world. Each subsequent call to map displays the next 20 locations, and so on.",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "displays the name of 20 location areas in the Pokemon world but each subsequent call displays the previous 20 locations",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "lists all the pokemon in the given area taking an argument",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "catch a pokemon",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "inspects details about a caught pokemon",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "checks current pokedex",
				callback:    commandPokedex,
			},
		},
		Cache:   pokecache.NewCache(5 * time.Minute),
		Pokedex: make(map[string]Pokemon),
	}
	startRepl(cfg)
}
