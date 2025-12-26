package types

import (
	"sync"
)

type GlobalVars struct {
	FileLogPath      string
	FileErrorLogPath string
}

type DBVars struct {
	DBIP       string
	DBPort     string
	DBUserName string
	DBPassword string
	DBName     string
	DBLogName  string
}

type Pokemon struct {
	Abilities []struct {
		Ability struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"ability" bson:"ability"`
		IsHidden bool `json:"is_hidden" bson:"isHidden"`
		Slot     int  `json:"slot" bson:"slot"`
	} `json:"abilities" bson:"abilities"`
	BaseExperience int `json:"base_experience" bson:"baseExperience"`
	Cries          struct {
		Latest string `json:"latest" bson:"latest"`
		Legacy string `json:"legacy" bson:"legacy"`
	} `json:"cries" bson:"cries"`
	Forms []struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"forms" bson:""`
	GameIndices []struct {
		GameIndex int `json:"game_index" bson:"gameIndex"`
		Version   struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"version" bson:"version"`
	} `json:"game_indices" bson:"gameIndices"`
	Height                 int    `json:"height" bson:"height"`
	HeldItems              []any  `json:"held_items" bson:"heldItems"`
	ID                     int    `json:"id" bson:"id"`
	IsDefault              bool   `json:"is_default" bson:"isDefault"`
	LocationAreaEncounters string `json:"location_area_encounters" bson:"locationAreaEncounters"`
	Moves                  []struct {
		Move struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"move" bson:"move"`
		VersionGroupDetails []struct {
			LevelLearnedAt  int `json:"level_learned_at" bson:"levelLearnedAt"`
			MoveLearnMethod struct {
				Name string `json:"name" bson:"name"`
				URL  string `json:"url" bson:"url"`
			} `json:"move_learn_method" bson:"moveLearnMethod"`
			VersionGroup struct {
				Name string `json:"name" bson:"name"`
				URL  string `json:"url" bson:"url"`
			} `json:"version_group" bson:"versionGroup"`
		} `json:"version_group_details" bson:"versionGroupDetails"`
	} `json:"moves" bson:"moves"`
	Name          string `json:"name" bson:"name"`
	Order         int    `json:"order" bson:"order"`
	PastAbilities []any  `json:"past_abilities" bson:"pastAbilities"`
	PastTypes     []any  `json:"past_types" bson:"pastTypes"`
	Species       struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"species" bson:"species"`
	Sprites struct {
		BackDefault      string `json:"back_default" bson:"backDefault"`
		BackFemale       string `json:"back_female" bson:"backFemale"`
		BackShiny        string `json:"back_shiny" bson:"backShiny"`
		BackShinyFemale  string `json:"back_shiny_female" bson:"backShinyFemale"`
		FrontDefault     string `json:"front_default" bson:"frontDefault"`
		FrontFemale      string `json:"front_female" bson:"frontFemale"`
		FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
		FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
		Other            struct {
			DreamWorld struct {
				FrontDefault string `json:"front_default" bson:"frontDefault"`
				FrontFemale  any    `json:"front_female" bson:"frontFemale"`
			} `json:"dream_world" bson:"dreamWorld"`
			Home struct {
				FrontDefault     string `json:"front_default" bson:"frontDefault"`
				FrontFemale      string `json:"front_female" bson:"frontFemale"`
				FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
				FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
			} `json:"home" bson:"home"`
			OfficialArtwork struct {
				FrontDefault string `json:"front_default" bson:"frontDefault"`
				FrontShiny   string `json:"front_shiny" bson:"frontShiny"`
			} `json:"official-artwork" bson:"officialArtwork"`
			Showdown struct {
				BackDefault      string `json:"back_default" bson:"backDefault"`
				BackFemale       string `json:"back_female" bson:"backFemale"`
				BackShiny        string `json:"back_shiny" bson:"backShiny"`
				BackShinyFemale  any    `json:"back_shiny_female" bson:"backShinyFemale"`
				FrontDefault     string `json:"front_default" bson:"frontDefault"`
				FrontFemale      string `json:"front_female" bson:"frontFemale"`
				FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
				FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
			} `json:"showdown" bson:"showdown"`
		} `json:"other" bson:"other"`
		Versions struct {
			GenerationI struct {
				RedBlue struct {
					BackDefault      string `json:"back_default" bson:"backDefault"`
					BackGray         string `json:"back_gray" bson:""`
					BackTransparent  string `json:"back_transparent" bson:"backTransparent"`
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontGray        string `json:"front_gray" bson:"frontGray"`
					FrontTransparent string `json:"front_transparent" bson:"frontTransparent"`
				} `json:"red-blue" bson:"redBlue"`
				Yellow struct {
					BackDefault      string `json:"back_default" bson:"backDefault"`
					BackGray         string `json:"back_gray" bson:""`
					BackTransparent  string `json:"back_transparent" bson:"backTransparent"`
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontGray        string `json:"front_gray" bson:"frontGray"`
					FrontTransparent string `json:"front_transparent" bson:"frontTransparent"`
				} `json:"yellow" bson:"yellow"`
			} `json:"generation-i" bson:"gen1"`
			GenerationIi struct {
				Crystal struct {
					BackDefault           string `json:"back_default" bson:"backDefault"`
					BackShiny             string `json:"back_shiny" bson:"backShiny"`
					BackShinyTransparent  string `json:"back_shiny_transparent" bson:"backShinyTransparent"`
					BackTransparent       string `json:"back_transparent" bson:"backTransparent"`
					FrontDefault          string `json:"front_default" bson:"frontDefault"`
					FrontShiny            string `json:"front_shiny" bson:"frontShiny"`
					FrontShinyTransparent string `json:"front_shiny_transparent" bson:"frontShinyTransparent"`
					FrontTransparent      string `json:"front_transparent" bson:"frontTransparent"`
				} `json:"crystal" bson:"crystal"`
				Gold struct {
					BackDefault      string `json:"back_default" bson:"backDefault"`
					BackShiny        string `json:"back_shiny" bson:"backShiny"`
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontTransparent string `json:"front_transparent" bson:"frontTransparent"`
				} `json:"gold" bson:"gold"`
				Silver struct {
					BackDefault      string `json:"back_default" bson:"backDefault"`
					BackShiny        string `json:"back_shiny" bson:"backShiny"`
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontTransparent string `json:"front_transparent" bson:"frontTransparent"`
				} `json:"silver" bson:"silver"`
			} `json:"generation-ii" bson:"gen2"`
			GenerationIii struct {
				Emerald struct {
					FrontDefault string `json:"front_default" bson:"frontDefault"`
					FrontShiny   string `json:"front_shiny" bson:"frontShiny"`
				} `json:"emerald" bson:"emerald"`
				FireredLeafgreen struct {
					BackDefault  string `json:"back_default" bson:"backDefault"`
					BackShiny    string `json:"back_shiny" bson:"backShiny"`
					FrontDefault string `json:"front_default" bson:"frontDefault"`
					FrontShiny   string `json:"front_shiny" bson:"frontShiny"`
				} `json:"firered-leafgreen" bson:"fireRed-leafGreen"`
				RubySapphire struct {
					BackDefault  string `json:"back_default" bson:"backDefault"`
					BackShiny    string `json:"back_shiny" bson:"backShiny"`
					FrontDefault string `json:"front_default" bson:"frontDefault"`
					FrontShiny   string `json:"front_shiny" bson:"frontShiny"`
				} `json:"ruby-sapphire" bson:"rubySapphire"`
			} `json:"generation-iii" bson:"gen3"`
			GenerationIv struct {
				DiamondPearl struct {
					BackDefault      string `json:"back_default" bson:"backDefault"`
					BackFemale       string `json:"back_female" bson:"backFemale"`
					BackShiny        string `json:"back_shiny" bson:"backShiny"`
					BackShinyFemale  string `json:"back_shiny_female" bson:"backShinyFemale"`
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontFemale      string `json:"front_female" bson:"frontFemale"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
				} `json:"diamond-pearl" bson:"diamondPearl"`
				HeartgoldSoulsilver struct {
					BackDefault      string `json:"back_default" bson:"backDefault"`
					BackFemale       string `json:"back_female" bson:"backFemale"`
					BackShiny        string `json:"back_shiny" bson:"backShiny"`
					BackShinyFemale  string `json:"back_shiny_female" bson:"backShinyFemale"`
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontFemale      string `json:"front_female" bson:"frontFemale"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
				} `json:"heartgold-soulsilver" bson:"heartGold-soulSilver"`
				Platinum struct {
					BackDefault      string `json:"back_default" bson:"backDefault"`
					BackFemale       string `json:"back_female" bson:"backFemale"`
					BackShiny        string `json:"back_shiny" bson:"backShiny"`
					BackShinyFemale  string `json:"back_shiny_female" bson:"backShinyFemale"`
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontFemale      string `json:"front_female" bson:"frontFemale"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
				} `json:"platinum" bson:"platinum"`
			} `json:"generation-iv" bson:"gen4"`
			GenerationV struct {
				BlackWhite struct {
					Animated struct {
						BackDefault      string `json:"back_default" bson:"backDefault"`
						BackFemale       string `json:"back_female" bson:"backFemale"`
						BackShiny        string `json:"back_shiny" bson:"backShiny"`
						BackShinyFemale  string `json:"back_shiny_female" bson:"backShinyFemale"`
						FrontDefault     string `json:"front_default" bson:"frontDefault"`
						FrontFemale      string `json:"front_female" bson:"frontFemale"`
						FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
						FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
					} `json:"animated" bson:"animated"`
					BackDefault      string `json:"back_default" bson:"backDefault"`
					BackFemale       string `json:"back_female" bson:"backFemale"`
					BackShiny        string `json:"back_shiny" bson:"backShiny"`
					BackShinyFemale  string `json:"back_shiny_female" bson:"backShinyFemale"`
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontFemale      string `json:"front_female" bson:"frontFemale"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
				} `json:"black-white" bson:"blackWhite"`
			} `json:"generation-v" bson:"gen5"`
			GenerationVi struct {
				OmegarubyAlphasapphire struct {
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontFemale      string `json:"front_female" bson:"frontFemale"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
				} `json:"omegaruby-alphasapphire" bson:"omegaRuby-alphaSapphire"`
				XY struct {
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontFemale      string `json:"front_female" bson:"frontFemale"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
				} `json:"x-y" bson:"xY"`
			} `json:"generation-vi" bson:"gen6"`
			GenerationVii struct {
				Icons struct {
					FrontDefault string `json:"front_default" bson:"frontDefault"`
					FrontFemale  any    `json:"front_female" bson:"frontFemale"`
				} `json:"icons" bson:"icons"`
				UltraSunUltraMoon struct {
					FrontDefault     string `json:"front_default" bson:"frontDefault"`
					FrontFemale      string `json:"front_female" bson:"frontFemale"`
					FrontShiny       string `json:"front_shiny" bson:"frontShiny"`
					FrontShinyFemale string `json:"front_shiny_female" bson:"frontShinyFemale"`
				} `json:"ultra-sun-ultra-moon" bson:"ultraSun-ultraMoon"`
			} `json:"generation-vii" bson:"gen7"`
			GenerationViii struct {
				Icons struct {
					FrontDefault string `json:"front_default" bson:"frontDefault"`
					FrontFemale  any    `json:"front_female" bson:"frontFemale"`
				} `json:"icons" bson:"icons"`
			} `json:"generation-viii" bson:"gen8"`
		} `json:"versions" bson:"versions"`
	} `json:"sprites" bson:"sprites"`
	Stats []struct {
		BaseStat int `json:"base_stat" bson:"baseStat"`
		Effort   int `json:"effort" bson:"effort"`
		Stat     struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"stat" bson:"stat"`
	} `json:"stats" bson:"stats"`
	Types []struct {
		Slot int `json:"slot" bson:"slot"`
		Type struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"type" bson:"type"`
	} `json:"types" bson:"types"`
	Weight int `json:"weight" bson:"weight"`
}

type TypeData struct {
	DamageRelations struct {
		DoubleDamageFrom []struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"double_damage_from" bson:"doubleDamageFrom"`
		DoubleDamageTo []struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"double_damage_to" bson:"doubleDamageTo"`
		HalfDamageFrom []struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"half_damage_from" bson:"halfDamageFrom"`
		HalfDamageTo []struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"half_damage_to" bson:"halfDamageTo"`
		NoDamageFrom []struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"no_damage_from" bson:"noDamageFrom"`
		NoDamageTo []struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"no_damage_to" bson:"noDamageTo"`
	} `json:"damage_relations" bson:"damageRelations"`
	GameIndices []struct {
		GameIndex  int `json:"game_index" bson:"gameIndex"`
		Generation struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"generation" bson:"generation"`
	} `json:"game_indices" bson:"gameIndices"`
	Generation struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"generation" bson:"generation"`
	ID              int `json:"id" bson:"id"`
	MoveDamageClass struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"move_damage_class" bson:"moveDamageClass"`
	Moves []struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"moves" bson:"moves"`
	Name  string `json:"name" bson:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"language" bson:"language"`
		Name string `json:"name" bson:"name"`
	} `json:"names" bson:"names"`
	PastDamageRelations []struct {
		DamageRelations struct {
			DoubleDamageFrom []struct {
				Name string `json:"name" bson:"name"`
				URL  string `json:"url" bson:"url"`
			} `json:"double_damage_from" bson:"doulbeDamageFrom"`
			DoubleDamageTo []struct {
				Name string `json:"name" bson:"name"`
				URL  string `json:"url" bson:"url"`
			} `json:"double_damage_to" bson:"doubleDamageTo"`
			HalfDamageFrom []struct {
				Name string `json:"name" bson:"name"`
				URL  string `json:"url" bson:"url"`
			} `json:"half_damage_from" bson:"halfDamageFrom"`
			HalfDamageTo []struct {
				Name string `json:"name" bson:"name"`
				URL  string `json:"url" bson:"url"`
			} `json:"half_damage_to" bson:"halfDamageTo"`
			NoDamageFrom []any `json:"no_damage_from" bson:""`
			NoDamageTo   []any `json:"no_damage_to" bson:""`
		} `json:"damage_relations" bson:"damageRelations"`
		Generation struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"generation" bson:"generation"`
	} `json:"past_damage_relations" bson:"pastDamageRelations"`
	Pokemon []struct {
		Pokemon struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"pokemon" bson:"pokemon"`
		Slot int `json:"slot" bson:"slot"`
	} `json:"pokemon" bson:"pokemon"`
}

// PokemonType will hold the name of the type
type PokemonType struct {
	TypeOne string `bson:"typeOne"`
	TypeTwo string `bson:"typeTwo"`
}

type Damage struct {
	DamageTaken struct {
		Name  map[string]string  `bson:"name"`
		Value map[string]float32 `bson:"value"`
	} `bson:"damageTaken"`
	DamageGiven struct {
		Name  map[string]string  `bson:"name"`
		Value map[string]float32 `bson:"value"`
	} `bson:"damageGiven"`
}

type Abilities struct {
	AbilityOne string `bson:"abilityOne"`
	AbilityTwo string `bson:"abilityTwo"`
}

type PokeStats struct {
	Total                 int `bson:"total"`
	Height                int `bson:"height"`
	Weight                int `bson:"weight"`
	PokemonHP             int `bson:"pokemonHP"`
	PokemonSpeed          int `bson:"pokemonSpeed"`
	PokemonAttack         int `bson:"pokemonAttack"`
	PokemonDefense        int `bson:"pokemonDefense"`
	PokemonSpecialAttack  int `bson:"pokemonSpecialAttack"`
	PokemonSpecialDefense int `bson:"pokemonSpecialDefense"`
}

type Encounters []struct {
	LocationArea struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"location_area" bson:"locationArea"`
	VersionDetails []struct {
		EncounterDetails []struct {
			Chance          int   `json:"chance" bson:"chance"`
			ConditionValues []any `json:"condition_values" bson:"conditionValues"`
			MaxLevel        int   `json:"max_level" bson:"maxLevel"`
			Method          struct {
				Name string `json:"name" bson:"name"`
				URL  string `json:"url" bson:"url"`
			} `json:"method" bson:"method"`
			MinLevel int `json:"min_level" bson:"minLevel"`
		} `json:"encounter_details" bson:"encounterDetails"`
		MaxChance int `json:"max_chance" bson:"maxChance"`
		Version   struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"version" bson:"version"`
	} `json:"version_details" bson:"versionDetails"`
}

type SavedPokemon struct {
	PokemonName string      `bson:"pokemonName"`
	PokeStats   PokeStats   `bson:"pokeStats"`
	Damage      Damage      `bson:"damage"`
	Type        PokemonType `bson:"type"`
	Abilities   Abilities   `bson:"abilities"`
	Encounters  Encounters  `bson:"encounters"`
	Picture     []byte      `bson:"picture"`
	PokedexID   int         `bson:"pokedexID"`
	FristRegion string      `bson:"fristRegion"`
}

type DBConnectionMonitor struct {
	Mutex       sync.Mutex
	Connections int
}

type Species struct {
	BaseHappiness int `json:"base_happiness" bson:"baseHappiness"`
	CaptureRate   int `json:"capture_rate" bson:"captureRate"`
	Color         struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"color" bson:"color"`
	EggGroups []struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"egg_groups" bson:"eggGroups"`
	EvolutionChain struct {
		URL string `json:"url" bson:"url"`
	} `json:"evolution_chain" bson:"evolutionChain"`
	EvolvesFromSpecies any `json:"evolves_from_species" bson:"evolesFromSpecies"`
	FlavorTextEntries  []struct {
		FlavorText string `json:"flavor_text" bson:"flavorText"`
		Language   struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"language" bson:"languages"`
		Version struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"version" bson:"version"`
	} `json:"flavor_text_entries" bson:"flavorTextEntries"`
	FormDescriptions []any `json:"form_descriptions" bson:"formDescriptions"`
	FormsSwitchable  bool  `json:"forms_switchable" bson:"formsSwitchable"`
	GenderRate       int   `json:"gender_rate" bson:"genderRate"`
	Genera           []struct {
		Genus    string `json:"genus" bson:"genus"`
		Language struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"language" bson:"language"`
	} `json:"genera" bson:"genera"`
	Generation struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"generation" bson:"generation"`
	GrowthRate struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"growth_rate" bson:"growthRate"`
	Habitat struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"habitat" bson:"habitat"`
	HasGenderDifferences bool   `json:"has_gender_differences" bson:"hasGenderDifferences"`
	HatchCounter         int    `json:"hatch_counter" bson:"hatchCounter"`
	ID                   int    `json:"id" bson:"id"`
	IsBaby               bool   `json:"is_baby" bson:"isBaby"`
	IsLegendary          bool   `json:"is_legendary" bson:"isLegendary"`
	IsMythical           bool   `json:"is_mythical" bson:"isMythical"`
	Name                 string `json:"name" bson:"name"`
	Names                []struct {
		Language struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"language" bson:"language"`
		Name string `json:"name" bson:"name"`
	} `json:"names" bson:"names"`
	Order             int `json:"order" bson:"order"`
	PalParkEncounters []struct {
		Area struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"area" bson:"area"`
		BaseScore int `json:"base_score" bson:"baseScore"`
		Rate      int `json:"rate" bson:"rate"`
	} `json:"pal_park_encounters" bson:"palParkEncounters"`
	PokedexNumbers []struct {
		EntryNumber int `json:"entry_number" bson:"entryNumber"`
		Pokedex     struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"pokedex" bson:"pokedex"`
	} `json:"pokedex_numbers" bson:"pokedexNumbers"`
	Shape struct {
		Name string `json:"name" bson:"name"`
		URL  string `json:"url" bson:"url"`
	} `json:"shape" bson:"shape"`
	Varieties []struct {
		IsDefault bool `json:"is_default" bson:"isDefault"`
		Pokemon   struct {
			Name string `json:"name" bson:"name"`
			URL  string `json:"url" bson:"url"`
		} `json:"pokemon" bson:"pokemon"`
	} `json:"varieties" bson:"varieties"`
}
