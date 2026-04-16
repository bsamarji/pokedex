package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.CaughtPokemon) == 0 {
		fmt.Println("you have not caught any pokemon")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.CaughtPokemon {
		fmt.Println(" -", pokemon.Name)
	}

	return nil
}