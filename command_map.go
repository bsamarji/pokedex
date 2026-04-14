package main

import (
	"encoding/json"
	"fmt"

	"github.com/bsamarji/pokedex/internal"
)

func commandMap(cfg *config, args... string) error {
	var locationAreas internal.LocationAreasResponse
	var err error

	switch {
	case cfg.Next != "":
		entry, ok := cfg.Cache.Get(cfg.Next)
		if ok {
			err = json.Unmarshal(entry, &locationAreas)
		} else {
			locationAreas, err = internal.GetLocationAreas(cfg.Next)
			if err == nil {
				cacheVal, _ := json.Marshal(locationAreas)
				cfg.Cache.Add(cfg.Next, cacheVal)
			}
		}
	case cfg.Next == "":
		locationAreas, err = internal.GetLocationAreas(cfg.DefaultLocationURL)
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
