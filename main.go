package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"pokedexAPI/db"
	"pokedexAPI/router"
	"pokedexAPI/tools"

	"github.com/joho/godotenv"
)

// main is the entry point of the program
func main() {
	const serverPort = ":6789"
	var err = godotenv.Load("./gVars.env")
	if err != nil {
		log.Fatalf("Error loading .env file\n%v", err)
	}
	var pokedexDB = db.DBInit(
		fmt.Sprintf(
			"mongodb://%s:%s@%s:%s",
			os.Getenv("DBUserName"),
			os.Getenv("DBPassword"),
			os.Getenv("DBIP"),
			os.Getenv("DBPort"),
		),
		os.Getenv("DBPath"),
	)
	var logDB = db.DBInit(
		fmt.Sprintf(
			"mongodb://%s:%s@%s:%s",
			os.Getenv("DBUserName"),
			os.Getenv("DBPassword"),
			os.Getenv("DBIP"),
			os.Getenv("DBPort"),
		),
		os.Getenv("DBLogPath"),
	)
	var router = router.NewRouter(serverPort, pokedexDB, logDB)
	err = http.ListenAndServe(serverPort, router)
	if err != nil {
		tools.LogFatal("There was an error starting the server", err)
	}

}
