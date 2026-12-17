package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Abedoulaye/Pokedex/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args []string) error
}

type config struct {
	commands map[string]cliCommand
	Next     string
	Previous string
	Cache    *pokecache.Cache
	Pokedex map[string]Pokemon
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	text = strings.TrimSpace(text)
	if len(text) == 0 {
		return []string{}
	}
	var res []string
	var i string
	for _, char := range text {
		if char == ' ' {
			if len(i) > 0 {
				res = append(res, i)
				i = ""
			}
		} else {
			i += string(char)
		}
	}
	res = append(res, i)
	return res
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin) // Scanner scanner = new Scanner(System.in);

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := cleanInput(scanner.Text())
		word := input[0]
		var command string
		for key := range cfg.commands {
			if word == key {
				command = key
			}
		}
		if command == "" {
			fmt.Println("Unknown command")
		} else {
			if err := cfg.commands[command].callback(cfg, input[1:]); err != nil {
				fmt.Printf("Error!: %v\n", err)
			}
		}
	}

}
