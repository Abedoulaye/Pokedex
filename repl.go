package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

var commands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "How to use this tool",
		callback:    commandHelp,
	},
}

var config struct{}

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

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin) // Scanner scanner = new Scanner(System.in);

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := cleanInput(scanner.Text())
		word := input[0]
		var command string
		for key := range commands {
			if word == key {
				command = key
			}
		}
		if command == "" {
			fmt.Println("Unknown command")
		} else {
			if err := commands[command].callback(); err != nil {
				fmt.Printf("Error!: %v\n", err)
			}
		}
	}

}
