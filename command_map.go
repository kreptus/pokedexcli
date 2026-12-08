package main

import (
	"fmt"
)

func commandMap(cfg *config, _ []string) error {

	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.Next)
	if err != nil {
		return err
	}

	cfg.Next = locationsResp.Next
	cfg.Previous = locationsResp.Previous
	
	for _, location := range locationsResp.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func commandMapb(cfg *config, _ []string) error {
	if cfg.Previous == nil {
		return fmt.Errorf("You are on the first page")
	}
	
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.Previous)
	if err != nil {
		return err
	}

	cfg.Next = locationsResp.Next
	cfg.Previous = locationsResp.Previous


	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}
