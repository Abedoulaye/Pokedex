package main

import (
	"fmt"
	"strings"
)

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("Must mention a pokemon to inspect")
	} else if len(args) > 1 {
		return fmt.Errorf("Only inspecting one pokmeon at a time is allowed")
	}

	pokemon := strings.ToLower(args[0])

	v, ok := cfg.Pokedex[pokemon]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	var result string
	result += fmt.Sprintf("Name: %s\n", v.Name)
	result += fmt.Sprintf("Height: %d\n", v.Height)
	result += fmt.Sprintf("Weight: %d\n", v.Weight)

	stats := "Stats:"
	for _, stat := range v.Stats {
		stats += fmt.Sprintf("\n  -%s: %d", stat.Stat.Name, stat.BaseStat)
	}

	types := "Types:"
	for _, t := range v.Types {
		types += fmt.Sprintf("\n  - %s", t.Type.Name)
	}

	fmt.Println(result + stats + "\n" + types)
	return nil
}
