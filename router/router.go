package router

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"pokedexAPI/db"
	"pokedexAPI/tools"
	"pokedexAPI/types"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"go.mongodb.org/mongo-driver/mongo"
)

var logDB *mongo.Database
var pokedexDB *mongo.Database

func NewRouter(
	port string,
	pokedexDBInit *mongo.Database,
	logDBInit *mongo.Database,

) *chi.Mux {

	//Set vars to be accessed in the router
	logDB = logDBInit
	pokedexDB = pokedexDBInit

	//Cors config
	var cors = cors.New(cors.Options{
		AllowedOrigins:   []string{"*", "localhost"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum cache duration of preflight requests
	})

	var mux = chi.NewRouter()
	mux.Use(cors.Handler)

	//End Points
	mux.Get("/", Index)

	//Endpoint to create the pokedexDB
	mux.Get("/CreatePokedexDB", CreatePokedexDB)

	//Endpoint to get all of the pokemon data from the DB
	mux.Get("/AllPokemon", GetAllPokemonData)

	//Endpoint to get pictures
	mux.Get("/PokePic/*", GetPokePic)

	//Endpoint to get single pokemon data with either url encoding or json
	mux.Get("/PokeData", GetPokemonData)
	mux.Post("/PokeData", GetPokemonData)

	mux.NotFound(NotFound)
	return mux
}

func Index(writer http.ResponseWriter, request *http.Request) {
	var urlParms = request.URL.Query()
	var jsonData, jsonError = tools.GetJSONFromBody(request)
	tools.CheckForBadRequst(urlParms, jsonError, jsonData, writer)
	if len(urlParms) != 0 {
		println("Do stuff with urlParms")
	} else if len(jsonData) != 0 {
		println("Do stuff with JSON")
	} else {
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
	}
}

func NotFound(writer http.ResponseWriter, request *http.Request) {
	http.Error(writer, "Endpoint not found", http.StatusNotFound)
}

// Endpoint to create the pokedex. This will get API data from pokeapi.co and save it in our DB.
func CreatePokedexDB(writer http.ResponseWriter, request *http.Request) {
	var numberOfPokemonString = os.Getenv("NumberOfPokemon")
	var numberOfPokemon, _ = strconv.Atoi(numberOfPokemonString)
	tools.LogMessage("New Pokedex DB started")
	for currentPokeID := 1; currentPokeID <= numberOfPokemon; currentPokeID++ {
		if currentPokeID%50 == 0 {
			tools.LogMessage(fmt.Sprintf("At pokemon #%d", currentPokeID))
		}

		var pokemonFound, err = db.FindOnePokemonByID(pokedexDB, currentPokeID)
		if err == nil && pokemonFound.PokedexID == 0 {
			var pokeData, err = tools.GetPokeData(currentPokeID)
			if err != nil {
				defer db.LogError(logDB, "There was an error getting data from the PokemonAPI", err)
				defer tools.LogErr("There was an error getting data from the PokemonAPI", err)
			} else {
				var pokemonName = tools.CapFirstLetter(pokeData.Name)
				var pokeStats types.PokeStats
				pokeStats.PokemonHP = pokeData.Stats[0].BaseStat             //HP
				pokeStats.PokemonAttack = pokeData.Stats[1].BaseStat         //Attack
				pokeStats.PokemonDefense = pokeData.Stats[2].BaseStat        //Defense
				pokeStats.PokemonSpecialAttack = pokeData.Stats[3].BaseStat  //Special-Attack
				pokeStats.PokemonSpecialDefense = pokeData.Stats[4].BaseStat //Special-Defense
				pokeStats.PokemonSpeed = pokeData.Stats[5].BaseStat          //Speed
				pokeStats.Total = pokeStats.PokemonHP +                      //Total overall score
					pokeStats.PokemonAttack +
					pokeStats.PokemonDefense +
					pokeStats.PokemonSpecialAttack +
					pokeStats.PokemonSpecialDefense +
					pokeStats.PokemonSpeed
				pokeStats.Height = pokeData.Height * 10 //Decimeter to CM conversion
				pokeStats.Weight = pokeData.Weight / 10 //hextagram to kg conversion

				//Get the image
				var imgPath = fmt.Sprintf("img/%s.webp", pokemonName)
				pokeImgFile, err := os.Open(imgPath)
				if err != nil {
					tools.LogErr(fmt.Sprintf("Image of %s was not found", imgPath), err)
					db.LogError(logDB, fmt.Sprintf("Image of %s was not found", imgPath), err)
				}

				//Convert img to []byte data
				pokeImg, err := io.ReadAll(pokeImgFile)
				if err != nil {
					tools.LogErr(fmt.Sprintf("Image of %s was not converted to []byte data", imgPath), err)
					db.LogError(logDB, fmt.Sprintf("Image of %s was not converted to []byte data", imgPath), err)
				}
				defer pokeImgFile.Close()

				var pokemonTypes = tools.FindTypes(pokeData)

				var damage types.Damage
				tools.SetDamage(&damage)
				if pokemonTypes.TypeOne != "" && pokemonTypes.TypeTwo != "" { //If both types are present
					typeOneData, err := tools.GetPokeTypeData(pokemonTypes.TypeOne)
					if err != nil {
						defer db.LogError(logDB, "There was an error getting data from the PokemonAPI", err)
						defer tools.LogErr("There was an error getting Pokemon Type Data from the API", err)
					} else {
						typeTwoData, err := tools.GetPokeTypeData(pokemonTypes.TypeTwo)
						if err != nil {
							defer db.LogError(logDB, "There was an error getting data from the PokemonAPI", err)
							defer tools.LogErr("There was an error getting Pokemon Type Data from the API", err)
						} else {
							tools.FindNoDamageFrom(typeOneData, &damage)
							tools.FindHalfDamageFrom(typeOneData, &damage)
							tools.FindDoubleDamageFrom(typeOneData, &damage)

							tools.FindNoDamageTo(typeOneData, &damage)
							tools.FindHalfDamageTo(typeOneData, &damage)
							tools.FindDoubleDamageTo(typeOneData, &damage)

							tools.FindNoDamageFrom(typeTwoData, &damage)
							tools.FindHalfDamageFrom(typeTwoData, &damage)
							tools.FindDoubleDamageFrom(typeTwoData, &damage)

							tools.FindNoDamageTo(typeTwoData, &damage)
							tools.FindHalfDamageTo(typeTwoData, &damage)
							tools.FindDoubleDamageTo(typeTwoData, &damage)
						}
					}
				} else if pokemonTypes.TypeOne != "" && pokemonTypes.TypeTwo == "" { //If only one
					typeOneData, err := tools.GetPokeTypeData(pokemonTypes.TypeOne)
					if err != nil {
						defer db.LogError(logDB, "There was an error getting data from the PokemonAPI", err)
						defer tools.LogErr("There was an error getting Pokemon Type Data from the API", err)
					}

					tools.FindNoDamageFrom(typeOneData, &damage)
					tools.FindHalfDamageFrom(typeOneData, &damage)
					tools.FindDoubleDamageFrom(typeOneData, &damage)

					tools.FindNoDamageTo(typeOneData, &damage)
					tools.FindHalfDamageTo(typeOneData, &damage)
					tools.FindDoubleDamageTo(typeOneData, &damage)
				}

				var abilities = tools.FindAbilities(pokeData)
				encoutnerData, err := tools.GetPokeEncounterData(currentPokeID)
				if err != nil {
					defer db.LogError(logDB, "There was an error getting encounter data from the API", err)
					defer tools.LogErr("There was an error getting encounter data from the API", err)
				}

				pokeSpecies, err := tools.GetPokeSpecies(currentPokeID)
				if err != nil {
					defer db.LogError(logDB, fmt.Sprintf("There was an error getting pokemon species data from the API at pokedex value of : %d", currentPokeID), err)
					defer tools.LogErr(fmt.Sprintf("There was an error getting pokemon species data from the API at pokedex value of : %d", currentPokeID), err)
				} else {
					fristRegion, err := tools.FindFirstRegion(pokeSpecies)
					if err != nil {
						defer db.LogError(logDB, fmt.Sprintf("There was an error with getting the first region for pokedex value of : %d", currentPokeID), err)
						defer tools.LogErr(fmt.Sprintf("There was an error with getting the first region for pokedex value of : %d", currentPokeID), err)
					} else {
						err = db.SavePokemon(
							pokedexDB, pokemonName, pokeStats, damage,
							pokemonTypes, abilities, encoutnerData,
							pokeImg, currentPokeID, fristRegion,
						)
						if err != nil {
							defer db.LogError(logDB, "There was an error saving pokemon data to the DB", err)
							defer tools.LogErr("There was an error saving pokemon data to the DB", err)
						}
						defer db.LogStandard(logDB, fmt.Sprintf("Pokemon %s with an pokedexID of %d was created", pokemonName, currentPokeID))
						//defer tools.LogMessage(fmt.Sprintf("\nPokemon %s with an pokedexID of %d was created", pokemonName, currentPokeID))
					}
				}
			}
		} else {
			defer db.LogStandard(logDB, fmt.Sprintf("Pokemon %s with an pokedexID of %d was found", pokemonFound.PokemonName, pokemonFound.PokedexID))
			//defer tools.LogMessage(fmt.Sprintf("\nPokemon %s with an pokedexID of %d was found", pokemonFound.PokemonName, pokemonFound.PokedexID))
		}
	}
	db.LogStandard(logDB, "Pokedex created")
	tools.LogMessage("Pokedex created")
}

func GetPokemonData(writer http.ResponseWriter, request *http.Request) {
	var urlParms = request.URL.Query()
	var jsonData, jsonError = tools.GetJSONFromBody(request)
	tools.CheckForBadRequst(urlParms, jsonError, jsonData, writer)
	if len(urlParms) != 0 {
		if urlParms.Has("pokeName") {
			pokemon, err := db.FindOnePokemonByName(pokedexDB, urlParms.Get("pokeName"))
			if err != nil {
				http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
			} else {
				pokemonJSON, err := json.Marshal(pokemon)
				if err != nil {
					http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
				}
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusOK)
				writer.Write(pokemonJSON)
			}
		} else if urlParms.Has("pokedexID") {
			pokedexID, err := strconv.Atoi(urlParms.Get("pokedexID"))
			if err != nil {
				http.Error(writer, "Pokedex ID was not a number", http.StatusBadRequest)
			} else {
				pokemon, err := db.FindOnePokemonByID(pokedexDB, pokedexID)
				if err != nil {
					http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
				} else if pokemon.PokedexID == 0 {
					numOfPokemon, _ := strconv.Atoi(os.Getenv("NumberOfPokemon"))
					writer.WriteHeader(http.StatusOK)
					writer.Write([]byte(fmt.Sprintf("Pokedex ID of %d was not found. Please provide a value between 1 and %d", pokedexID, numOfPokemon)))
				} else {
					pokemonJSON, err := json.Marshal(pokemon)
					if err != nil {
						http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
					}
					writer.Header().Set("Content-Type", "application/json")
					writer.WriteHeader(http.StatusOK)
					writer.Write(pokemonJSON)
				}
			}
		} else {
			defer db.LogError(logDB, fmt.Sprintf("Missing urlKeys at %s\nlooking for pokeName or pokedexID", tools.GetCurrentFunc()), fmt.Errorf("missing url keys"))
			defer tools.LogErr(fmt.Sprintf("Missing urlKeys at %s\nlooking for pokeName or pokedexID", tools.GetCurrentFunc()), fmt.Errorf("missing url keys"))
		}
	} else if len(jsonData) != 0 {
		if jsonData["pokeName"].(string) != "" {
			pokemon, err := db.FindOnePokemonByName(pokedexDB, urlParms.Get("pokeName"))
			if err != nil {
				http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
			} else {
				pokemonJSON, err := json.Marshal(pokemon)
				if err != nil {
					http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
				}
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusOK)
				writer.Write(pokemonJSON)
			}
		} else if jsonData["pokedexID"] != "" {
			pokemon, err := db.FindOnePokemonByID(pokedexDB, jsonData["pokedexID"].(int))
			if err != nil {
				http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
			} else {
				pokemonJSON, err := json.Marshal(pokemon)
				if err != nil {
					http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
				}
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusOK)
				writer.Write(pokemonJSON)
			}
		} else {
			defer db.LogError(logDB, fmt.Sprintf("Missing json keys at %s\nlooking for pokeName or pokedexID", tools.GetCurrentFunc()), fmt.Errorf("missing json keys"))
			defer tools.LogErr(fmt.Sprintf("Missing json at %s\nlooking for pokeName or pokedexID", tools.GetCurrentFunc()), fmt.Errorf("missing json keys"))
		}
	} else {
		http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
	}
}

func GetAllPokemonData(writer http.ResponseWriter, request *http.Request) {
	var pokemon, err = db.FindAllPokemon(pokedexDB)
	if err != nil {
		http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
	} else {
		pokemonJSON, err := json.Marshal(pokemon)
		if err != nil {
			http.Error(writer, "Something broke try again soon!", http.StatusInternalServerError)
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.Write(pokemonJSON)
		writer.WriteHeader(http.StatusOK)
	}
}

func GetPokePic(writer http.ResponseWriter, request *http.Request) {
	var fileName, err = tools.FindEndOfURL(request.URL.Path)
	var imgPath = fmt.Sprintf("img/%s", fileName)
	file, err := os.Open(imgPath)
	if err != nil {
		http.Error(writer, fmt.Sprintf("Image of %s was not found", fileName), http.StatusNotFound)
		return
	}
	defer file.Close()

	writer.Header().Set("Content-Type", "image/webp")

	_, err = os.Stat(imgPath)
	if err != nil {
		http.Error(writer, fmt.Sprintf("Error sending %s", fileName), http.StatusInternalServerError)
		return
	}

	http.ServeFile(writer, request, imgPath)
}
