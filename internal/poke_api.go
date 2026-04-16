package internal

import (
	"encoding/json"
	"net/http"
)

type LocationAreaResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreasResponse struct {
	Count    int                  `json:"count"`
	Next     string               `json:"next"`
	Previous string               `json:"previous"`
	Results  []LocationAreaResult `json:"results"`
}

type LocationExploreResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
    ID             int    `json:"id"`
    Name           string `json:"name"`
    BaseExperience int    `json:"base_experience"`
    Height         int    `json:"height"`
    Weight         int    `json:"weight"`
    Stats          []struct {
        BaseStat int `json:"base_stat"`
        Effort   int `json:"effort"`
        Stat     struct {
            Name string `json:"name"`
            URL  string `json:"url"`
        } `json:"stat"`
    } `json:"stats"`
    Types []struct {
        Slot int `json:"slot"`
        Type struct {
            Name string `json:"name"`
            URL  string `json:"url"`
        } `json:"type"`
    } `json:"types"`
}

func GetLocationAreas(path string) (LocationAreasResponse, error) {
	req, err := http.NewRequest("GET", path, nil)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return LocationAreasResponse{}, err
	}
	defer res.Body.Close()

	var locationResponse LocationAreasResponse
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locationResponse)
	if err != nil {
		return LocationAreasResponse{}, err
	}

	return locationResponse, nil
}

func ExploreLocationArea(path string) (LocationExploreResponse, error) {
	req, err := http.NewRequest("GET", path, nil)
	if err != nil {
		return LocationExploreResponse{}, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return LocationExploreResponse{}, err
	}
	defer res.Body.Close()

	var exploreResponse LocationExploreResponse
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&exploreResponse)
	if err != nil {
		return LocationExploreResponse{}, err
	}

	return exploreResponse, nil
}

func GetPokemon(path string) (Pokemon, error) {
	req, err := http.NewRequest("GET", path, nil)
	if err != nil {
		return Pokemon{}, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	var pokemonResponse Pokemon
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&pokemonResponse)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemonResponse, nil
}