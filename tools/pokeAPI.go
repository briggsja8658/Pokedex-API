package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"pokedexAPI/types"
	"regexp"
)

func GetPokeData(pokedexID int) (types.Pokemon, error) {
	var pokeData types.Pokemon
	res, err := http.Get(fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%d/", pokedexID))
	if err != nil {
		defer LogErr(fmt.Sprintf("There was an error with the API endpoint of %s", fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%d/", pokedexID)), err)
		return pokeData, err
	}

	if res.StatusCode != http.StatusOK {
		defer LogErr(fmt.Sprintf("http status was not 200 and was %d", res.StatusCode), fmt.Errorf(fmt.Sprintf("http status was not 200 %d", res.StatusCode)))
		return pokeData, fmt.Errorf(fmt.Sprintf("http status was not 200 and was %d", res.StatusCode))
	}

	byteData, err := io.ReadAll(res.Body)
	if err != nil {
		defer LogErr("Error reading result body into byte data", err)
		return pokeData, err
	}

	err = json.Unmarshal(byteData, &pokeData)
	if err != nil {
		defer LogErr("Error reading byte data into json object", err)
		return pokeData, err
	}

	res.Body.Close()

	return pokeData, nil
}

func GetPokeTypeData(pokemonType string) (types.TypeData, error) {
	var typeData types.TypeData
	res, err := http.Get(fmt.Sprintf("https://pokeapi.co/api/v2/type/%s/", pokemonType))
	if err != nil {
		defer LogErr(fmt.Sprintf("There was an error with the API endpoint of %s", fmt.Sprintf("https://pokeapi.co/api/v2/type/%s/", pokemonType)), err)
		return typeData, err
	}

	if res.StatusCode != http.StatusOK {
		defer LogErr(fmt.Sprintf("http status was not 200 and was %d", res.StatusCode), fmt.Errorf(fmt.Sprintf("http status was not 200 %d", res.StatusCode)))
		return typeData, fmt.Errorf(fmt.Sprintf("http status was not 200 and was %d", res.StatusCode))
	}

	byteData, err := io.ReadAll(res.Body)
	if err != nil {
		defer LogErr("Error reading result body into byte data", err)
		return typeData, err
	}

	err = json.Unmarshal(byteData, &typeData)
	if err != nil {
		defer LogErr("Error reading byte data into json object", err)
		return typeData, err
	}

	res.Body.Close()

	return typeData, nil
}

func GetPokeEncounterData(pokedexID int) (types.Encounters, error) {
	var encounters types.Encounters
	res, err := http.Get(fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%d/encounters", pokedexID))
	if err != nil {
		defer LogErr(fmt.Sprintf("There was an error with the API endpoint of %s", fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%d/encounters", pokedexID)), err)
		return encounters, err
	}

	if res.StatusCode != http.StatusOK {
		defer LogErr(fmt.Sprintf("http status was not 200 and was %d", res.StatusCode), fmt.Errorf(fmt.Sprintf("http status was not 200 %d", res.StatusCode)))
		return encounters, fmt.Errorf(fmt.Sprintf("http status was not 200 and was %d", res.StatusCode))
	}

	byteData, err := io.ReadAll(res.Body)
	if err != nil {
		defer LogErr("Error reading result body into byte data", err)
		return encounters, err
	}

	err = json.Unmarshal(byteData, &encounters)
	if err != nil {
		defer LogErr("Error reading byte data into json object", err)
		return encounters, err
	}

	res.Body.Close()

	return encounters, nil
}

func FindDoubleDamageFrom(typeData types.TypeData, damage *types.Damage) {
	for x := 0; x < len(typeData.DamageRelations.DoubleDamageFrom); x++ {
		damage.DamageTaken.Name[typeData.DamageRelations.DoubleDamageFrom[x].Name] = typeData.DamageRelations.DoubleDamageFrom[x].Name
		damage.DamageTaken.Value[typeData.DamageRelations.DoubleDamageFrom[x].Name] *= 2.0
	}
}

func FindDoubleDamageTo(typeData types.TypeData, damage *types.Damage) {
	for x := 0; x < len(typeData.DamageRelations.DoubleDamageTo); x++ {
		damage.DamageGiven.Name[typeData.DamageRelations.DoubleDamageTo[x].Name] = typeData.DamageRelations.DoubleDamageTo[x].Name
		damage.DamageGiven.Value[typeData.DamageRelations.DoubleDamageTo[x].Name] *= 2.0
	}
}

func FindHalfDamageFrom(typeData types.TypeData, damage *types.Damage) {
	for x := 0; x < len(typeData.DamageRelations.HalfDamageFrom); x++ {
		damage.DamageTaken.Name[typeData.DamageRelations.HalfDamageFrom[x].Name] = typeData.DamageRelations.HalfDamageFrom[x].Name
		damage.DamageTaken.Value[typeData.DamageRelations.HalfDamageFrom[x].Name] *= .5
	}
}

func FindHalfDamageTo(typeData types.TypeData, damage *types.Damage) {
	for x := 0; x < len(typeData.DamageRelations.HalfDamageTo); x++ {
		damage.DamageGiven.Name[typeData.DamageRelations.HalfDamageTo[x].Name] = typeData.DamageRelations.HalfDamageTo[x].Name
		damage.DamageGiven.Value[typeData.DamageRelations.HalfDamageTo[x].Name] *= .5
	}
}

func FindNoDamageFrom(typeData types.TypeData, damage *types.Damage) {
	for x := 0; x < len(typeData.DamageRelations.NoDamageFrom); x++ {
		damage.DamageTaken.Name[typeData.DamageRelations.NoDamageFrom[x].Name] = typeData.DamageRelations.NoDamageFrom[x].Name
		damage.DamageTaken.Value[typeData.DamageRelations.NoDamageFrom[x].Name] = 0
	}
}

func FindNoDamageTo(typeData types.TypeData, damage *types.Damage) {
	for x := 0; x < len(typeData.DamageRelations.NoDamageTo); x++ {
		damage.DamageGiven.Name[typeData.DamageRelations.NoDamageTo[x].Name] = typeData.DamageRelations.NoDamageTo[x].Name
		damage.DamageGiven.Value[typeData.DamageRelations.NoDamageTo[x].Name] = 0
	}
}

func FindAbilities(pokeData types.Pokemon) types.Abilities {
	var abilities types.Abilities
	if len(pokeData.Abilities) == 2 {
		abilities.AbilityOne = pokeData.Abilities[0].Ability.Name
		abilities.AbilityTwo = pokeData.Abilities[1].Ability.Name
	} else {
		abilities.AbilityOne = pokeData.Abilities[0].Ability.Name
		abilities.AbilityTwo = ""
	}
	return abilities
}

func FindTypes(pokeData types.Pokemon) types.PokemonType {
	var pokemonType types.PokemonType
	if len(pokeData.Types) == 2 {
		pokemonType.TypeOne = pokeData.Types[0].Type.Name
		pokemonType.TypeTwo = pokeData.Types[1].Type.Name
	} else {
		pokemonType.TypeOne = pokeData.Types[0].Type.Name
		pokemonType.TypeTwo = ""
	}
	return pokemonType
}

func FindFirstRegion(pokeSpecies types.Species) (string, error) {
	var fristRegionRaw = ""
	if len(pokeSpecies.PokedexNumbers) == 1 {
		fristRegionRaw = pokeSpecies.PokedexNumbers[0].Pokedex.Name
	} else {
		fristRegionRaw = pokeSpecies.PokedexNumbers[1].Pokedex.Name
	}
	var fristRegion = ""
	var regex, err = regexp.Compile(`[a-zA-Z]+?\-`)
	if err != nil {
		LogErr("Error compling regex", err)
		return "", err
	}

	//Remove the "orginal-" prefex from the regeion name
	var matches = regex.Split(fristRegionRaw, -1)
	var matchesLen = len(matches)
	if matchesLen == 1 {
		fristRegion = matches[0]
	} else if matchesLen == 2 {
		if matches[1] == "central" || matches[1] == "coastal" ||
			matches[1] == "mountain" || matches[1] == "southern" {
			fristRegion = "kalos"
		} else {
			fristRegion = matches[1]
		}
	} else if matchesLen == 3 {
		fristRegion = "isle-of-Armor"
	} else {
		LogErr("There was an error removing region prefex", err)
		return "", err
	}

	fristRegion = CapFirstLetter(fristRegion)
	return fristRegion, nil
}

func GetPokeSpecies(pokedexID int) (types.Species, error) {
	var pokeSpecies types.Species
	res, err := http.Get(fmt.Sprintf("https://pokeapi.co/api/v2/pokemon-species/%d/", pokedexID))
	if err != nil {
		defer LogErr(fmt.Sprintf("There was an error with the API endpoint of %s", fmt.Sprintf("https://pokeapi.co/api/v2/pokemon-species/%d/", pokedexID)), err)
		return pokeSpecies, err
	}

	if res.StatusCode != http.StatusOK {
		defer LogErr(fmt.Sprintf("http status was not 200 and was %d", res.StatusCode), fmt.Errorf(fmt.Sprintf("http status was not 200 %d", res.StatusCode)))
		return pokeSpecies, fmt.Errorf(fmt.Sprintf("http status was not 200 and was %d", res.StatusCode))
	}

	byteData, err := io.ReadAll(res.Body)
	if err != nil {
		defer LogErr("Error reading result body into byte data", err)
		return pokeSpecies, err
	}

	err = json.Unmarshal(byteData, &pokeSpecies)
	if err != nil {
		defer LogErr("Error reading byte data into json object", err)
		return pokeSpecies, err
	}

	res.Body.Close()

	return pokeSpecies, nil
}
