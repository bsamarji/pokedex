package main

import (
	"fmt"
	"math/rand"

	"github.com/bsamarji/pokedex/internal"
)

func commandCatch(cfg *config, args ...string) error {
	const catchThreshold int = 30

	if len(args) == 0 {
		return fmt.Errorf("you must provide a pokemon name")
	}

	fullPath := cfg.BasePokemonURL + args[0]

	pokemon, err := internal.GetPokemon(fullPath)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	catchChance := rand.Intn(pokemon.BaseExperience)

	if catchChance < catchThreshold {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.CaughtPokemon[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}
