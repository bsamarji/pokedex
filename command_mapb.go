package main

import (
	"encoding/json"
	"fmt"

	"github.com/bsamarji/pokedex/internal"
)

func commandMapB(cfg *config, args... string) error {
	var locationAreas internal.LocationAreasResponse
	var err error

	fmt.Println(cfg.Previous)

	switch {
	case cfg.Previous != "":
		entry, ok := cfg.Cache.Get(cfg.Previous)
		if ok {
			err = json.Unmarshal(entry, &locationAreas)
		}
		locationAreas, err = internal.GetLocationAreas(cfg.Previous)
		if err == nil {
			cacheVal, _ := json.Marshal(locationAreas)
			cfg.Cache.Add(cfg.Previous, cacheVal)

		}
	case cfg.Next == "":
		fmt.Println("you're on the first page")
		return nil
	}
	if err != nil {
		fmt.Printf("Error fetching location areas: %v\n", err)
		return err
	}

	for _, area := range locationAreas.Results {
		fmt.Println(area.Name)
	}

	cfg.Next = locationAreas.Next
	cfg.Previous = locationAreas.Previous

	return nil
}
