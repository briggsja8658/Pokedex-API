package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"pokedexAPI/tools"
	"pokedexAPI/types"
	"runtime/debug"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

/*
DBInit details
Max connection pool size 50 (if there is a surge of request all at once)
Min connection pool size 15 (to make sure there is enough for a single upper level class)
Idle connection time is 3 mins
context is set to "TODO"

	As of right now there doesn't seem to be value in setting conditions on connections.
	If in the future this changes context is part of the standard Golang lib. Choose the best
	one for the problem
*/
func DBInit(connectionString string, dbName string) *mongo.Database {
	var poolMonitor = createPoolMonitor()
	var clientOptions = options.Client().ApplyURI(connectionString).
		SetMaxPoolSize(50).
		SetMinPoolSize(1).
		SetMaxConnIdleTime(5 * time.Minute).
		SetPoolMonitor(poolMonitor)

	var client, err = mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatalf(fmt.Sprintf("There was an error connecting to %s with an error of\n%s", connectionString, err))
	}

	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatalf(fmt.Sprintf("There was an error pinging mongodb at %s with an error of\n%s", connectionString, err))
	}

	return client.Database(dbName)
}

func createPoolMonitor() *event.PoolMonitor {
	dbCM := &types.DBConnectionMonitor{}
	poolMonitor := &event.PoolMonitor{
		Event: func(evt *event.PoolEvent) {
			switch evt.Type {
			case event.ConnectionCreated:
				connectionStarted(dbCM)
			case event.ConnectionClosed:
				connectionClosed(dbCM)
			}
		},
	}
	return poolMonitor
}

func connectionStarted(dbCM *types.DBConnectionMonitor) {
	dbCM.Mutex.Lock()
	defer dbCM.Mutex.Unlock()
	dbCM.Connections++
	defer tools.LogMessage(fmt.Sprintf("Connection started. Total connections: %d", dbCM.Connections))
}

func connectionClosed(dbCM *types.DBConnectionMonitor) {
	dbCM.Mutex.Lock()
	defer dbCM.Mutex.Unlock()
	dbCM.Connections--
	defer tools.LogMessage(fmt.Sprintf("Connection closed. Total connections: %d", dbCM.Connections))
}

func LogFatal(logDB *mongo.Database, message string, err error) {
	var logCollection = logDB.Collection(os.Getenv("LogCollection"))

	_, err = logCollection.InsertOne(context.TODO(), bson.D{
		{Key: "logID", Value: tools.GenerateID()},
		{Key: "logType", Value: os.Getenv("ErrorLogName")},
		{Key: "message", Value: message},
		{Key: "error", Value: err.Error()},
		{Key: "stackTrace", Value: string(debug.Stack())},
		{Key: "timeMS", Value: time.Now().UnixMilli()},
		{Key: "timeReadable", Value: tools.CreateReadableTime(time.Now())},
	})
	if err != nil {
		tools.LogErr("There was an error logging an error to the db", err)
	}
}

func LogError(logDB *mongo.Database, message string, err error) {
	var logCollection = logDB.Collection(os.Getenv("LogCollection"))

	_, err = logCollection.InsertOne(context.TODO(), bson.D{
		{Key: "logID", Value: tools.GenerateID()},
		{Key: "logType", Value: os.Getenv("ErrorLogName")},
		{Key: "message", Value: message},
		{Key: "error", Value: err.Error()},
		{Key: "stackTrace", Value: string(debug.Stack())},
		{Key: "timeMS", Value: time.Now().UnixMilli()},
		{Key: "timeReadable", Value: tools.CreateReadableTime(time.Now())},
	})
	if err != nil {
		tools.LogErr("There was an error logging an error to the db", err)
	}
}

func LogStandard(logDB *mongo.Database, message string) {
	var logCollection = logDB.Collection(os.Getenv("StandardLogName"))

	var _, err = logCollection.InsertOne(context.TODO(), bson.D{
		{Key: "logID", Value: tools.GenerateID()},
		{Key: "logType", Value: os.Getenv("StandardLogName")},
		{Key: "message", Value: message},
		{Key: "timeMS", Value: time.Now().UnixMilli()},
		{Key: "timeReadable", Value: tools.CreateReadableTime(time.Now())},
	})
	if err != nil {
		tools.LogErr("There was an error logging an error to the db", err)
	}
}

func SavePokemon(
	pokedexDB *mongo.Database,
	pokemonName string,
	pokeStats types.PokeStats,
	damage types.Damage,
	pokemonType types.PokemonType,
	abilities types.Abilities,
	encounterData types.Encounters,
	picture []byte,
	pokedexID int,
	fristRegion string,
) error {

	var savePokeData types.SavedPokemon
	savePokeData.PokemonName = pokemonName
	savePokeData.PokeStats = pokeStats
	savePokeData.Damage = damage
	savePokeData.Type = pokemonType
	savePokeData.Abilities = abilities
	savePokeData.Encounters = encounterData
	savePokeData.Picture = picture
	savePokeData.PokedexID = pokedexID
	savePokeData.FristRegion = fristRegion

	var pokedexCollection = pokedexDB.Collection(os.Getenv("PokedexCollection"))
	_, err := pokedexCollection.InsertOne(context.TODO(), savePokeData)
	if err != nil {
		tools.LogErr("There was an error inserting a document", err)
		return err
	}

	return nil
}

func FindOnePokemonByID(pokedexDB *mongo.Database, pokedexID int) (types.SavedPokemon, error) {
	var pokemon types.SavedPokemon
	var pokedexCollection = pokedexDB.Collection(os.Getenv("PokedexCollection"))
	var err = pokedexCollection.FindOne(context.TODO(), bson.M{"pokedexID": pokedexID}).Decode(&pokemon)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			//defer tools.LogMessage(fmt.Sprintf("Did not find pokedex entry of %d", pokedexID))
			return pokemon, nil
		} else {
			//defer tools.LogErr("There was an error looking for a document", err)
			return pokemon, err
		}
	}

	return pokemon, nil
}

func FindOnePokemonByName(pokedexDB *mongo.Database, pokeName string) (types.SavedPokemon, error) {
	var pokemon types.SavedPokemon
	var pokedexCollection = pokedexDB.Collection(os.Getenv("PokedexCollection"))
	var err = pokedexCollection.FindOne(context.TODO(), bson.M{"pokemonName": pokeName}).Decode(&pokemon)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			defer tools.LogMessage(fmt.Sprintf("Did not find pokedex name of %s", pokeName))
			return pokemon, nil
		} else {
			defer tools.LogErr("There was an error looking for a document", err)
			return pokemon, err
		}
	}
	return pokemon, nil
}

func FindAllPokemon(pokedexDB *mongo.Database) ([]types.SavedPokemon, error) {
	var allPokemon []types.SavedPokemon
	var pokemon types.SavedPokemon
	var pokedexCollection = pokedexDB.Collection(os.Getenv("PokedexCollection"))
	var cursor, err = pokedexCollection.Find(context.TODO(), bson.M{})
	if err != nil {
		return allPokemon, err
	} else {
		var docCount = 0
		for cursor.Next(context.TODO()) {
			err := cursor.Decode(&pokemon)
			if err != nil {
				return allPokemon, err
			}
			allPokemon = append(allPokemon, pokemon)
			docCount++
		}
	}
	return allPokemon, nil
}

// func closeConnection(currentDB *mongo.Database) {
// 	var err = currentDB.Client().Disconnect(context.TODO())
// 	if err != nil {
// 		tools.LogErr("There was an error closing one of the connections", err)
// 	}
// }
