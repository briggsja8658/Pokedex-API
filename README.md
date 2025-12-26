# Pokedex API
- High level
    * Pokedex API is a Go service that builds a MongoDB-backed Pokedex from PokeAPI.
    * It fetches Pokemon stats, types, encounters, and images, then stores them locally.
    * The API exposes endpoints for full datasets, single Pokemon, and images.
    * Logging is written to MongoDB and local log files.
    * Designed for local use and experimentation for the students. Also a good aid for other professors teaching coding classes


# Features
- Primary Goal
   * Provide a local Pokedex API backed by MongoDB so we can locally host data with API's.

- Clients can
   * Build the Pokedex database from PokeAPI.
   * Query all Pokemon or a single Pokemon by name or ID.
   * Fetch stored sprite images.

- Administration can
   * No features yet


# Tech
- Server
    * Go (net/http)
    * Routing with chi
    * MongoDB driver
- Client
    * N/A (API only)
- DB
    * MongoDB


# Prerequisites
- Go (1.18+ recommended)
- MongoDB instance reachable from the API
- `gvars.env` with values for
    * `DBUserName`, `DBPassword`, `DBIP`, `DBPort`, `DBPath`, `DBLogPath`
    * `PokedexCollection`, `LogCollection`, `NumberOfPokemon`


# Run the project
- Clone the repository (if not already cloned)
    * git clone `https://github.com/briggsja8658/Pokedex-API.git`
    * cd Pokedex-API
- Start
    * go run main.go
- Go to
    * `http://localhost:6789` in your browser.


# Project structure (top-level)
- `main.go` - application entry point
- `router/` - HTTP routes and handlers
- `db/` - MongoDB access and queries
- `tools/` - PokeAPI calls and helpers
- `types/` - data structures
- `img/` - Pokemon image assets
- `gvars.env` - local configuration


# Notes
- Data and logs
    * Database population calls `https://pokeapi.co/`
    * Logs are written to MongoDB and `general.log` and `error.log`
- Git
    * `gvars.env` contains credentials and should stay local
