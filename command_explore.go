package main

import (
	"encoding/json"
	"fmt"

	"github.com/bsamarji/pokedex/internal"
)

func commandExplore(cfg *config, args... string) error {
	var exploreResponse internal.LocationExploreResponse
	var err error

	if len(args) == 0 {
		return fmt.Errorf("you must provide a location name")
	}
	fullPath := cfg.DefaultLocationURL + args[0]

	exploreResponse, err = internal.ExploreLocationArea(fullPath)
	if err == nil {
		cacheVal, _ := json.Marshal(exploreResponse)
		cfg.Cache.Add(fullPath, cacheVal)
	}
	if err != nil {
		fmt.Printf("Error exploring location area: %v\n", err)
		return err
	}

	fmt.Printf("Exploring %s...\n", args[0])
	fmt.Println("Found Pokemon")
	for _, encounter := range exploreResponse.PokemonEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}

	return nil
}

