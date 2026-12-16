package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func commandMapb(cfg *config, args []string) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	jsonStuff, ok := cfg.Cache.Get(cfg.Previous)
	if ok {
		cached, ok := jsonStuff.(response)
		if !ok {
			return fmt.Errorf("cache: unexpected type for %s", cfg.Previous)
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
	req, err := http.NewRequest("GET", cfg.Previous, nil)
	if err != nil {
		return err
	}

	client := &http.Client{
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

	cfg.Cache.Add(cfg.Previous, res)
	cfg.Next = res.Next
	cfg.Previous = res.Previous

	var result string

	for _, jsonObj := range res.Results {
		result += jsonObj.Name + "\n"
	}

	fmt.Println(result)

	return nil
}
