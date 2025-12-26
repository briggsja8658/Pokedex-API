package tools

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"pokedexAPI/types"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/fatih/color"
)

// Create multiple ids
func GenerateMultipleIDs(idsNeeded int) []int {
	var ids []int
	for i := 0; i < idsNeeded; i++ {
		rand.Seed(time.Now().UnixNano())       //Base the Seed on current time
		var randomInt = rand.Intn(10000000001) // Random int between 0 and 10 Billion
		ids = append(ids, randomInt)
	}
	return ids
}

// Create a single id
func GenerateID() int {
	randomID := rand.Intn(10000000001) // Generate a random integer between 0 and 10 Billion
	return randomID
}

// Create a random int within the given range. 1 through intRange
func RandomIntRange(intRange int) int {
	rand.Seed(time.Now().UnixNano()) //Base the Seed on current time
	var randomInt = rand.Intn(intRange + 1)
	return randomInt
}

// CurrentFuncName returns a string of the current function
func CurrentFuncName() string {
	pc, _, _, _ := runtime.Caller(1)
	funcName := runtime.FuncForPC(pc).Name()
	return funcName
}

// LogFatal logs the err and stack trace then ends the program
func LogFatal(message string, err error) {
	//Log to file
	var logFile, _ = os.OpenFile(os.Getenv("FileLogPath"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	log.SetOutput(logFile)
	log.Printf("\n\n\nA FATAL ERROR HAS OCCURED\n%s\n%v\n%s", message, err, debug.Stack())
	logFile.Close()

	//Show on console
	var redLog = color.New(color.BgHiRed)
	redLog.Printf("\n\n\nA FATAL ERROR HAS OCCURED\n%s\n%v\n%s", message, err, debug.Stack())

	//End program
	os.Exit(1)
}

// Log the error and stack trace without ending the program
func LogErr(message string, err error) {
	//Log to file
	var timeNow = time.Now()
	var readableTime = CreateReadableTime(timeNow)
	var logFile, _ = os.OpenFile(os.Getenv("FileLogPath"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	log.SetOutput(logFile)
	log.Printf("\n\nA non-fatal error has occurred\n%s\n%v\n%sAT : %s\n\n\n", message, err, debug.Stack(), readableTime)
	logFile.Close()

	//Print to console
	var cyanLog = color.New(color.BgHiCyan)
	cyanLog.Printf("\n\n\nA non-fatal error has occurred\n%s\n%v\n%sAT : %s\n\n\n", message, err, debug.Stack(), readableTime)
}

// Log a message, this is intended to track events in the app
func LogMessage(message string) {
	//Log to file
	var timeNow = time.Now()
	var readableTime = CreateReadableTime(timeNow)
	var logFile, _ = os.OpenFile(os.Getenv("FileLogPath"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	log.SetOutput(logFile)
	log.Printf("\n\nGeneral message\n%s AT : %s\n\n\n", message, readableTime)
	logFile.Close()

	//Print to console
	greenLog := color.New(color.BgHiGreen)
	greenLog.Printf("\n\n\nGeneral message\n%s AT: %s", message, readableTime)
}

// Get the current IP of the server
func GetServerIP() string {
	var addrs, err = net.InterfaceAddrs()
	if err != nil {
		log.Fatalf(fmt.Sprintf("There was an error getting ip address with an error of\n%s", err))
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "0.0.0.0/0"
}

// Get Json from the request body. If nothing return an empty map
func GetJSONFromBody(request *http.Request) (map[string]interface{}, error) {
	var byteData, err = io.ReadAll(request.Body)
	var jsonData map[string]interface{}
	if err != nil {
		err = json.Unmarshal(byteData, &jsonData)
		if err != nil {
			return jsonData, nil
		} else {
			return jsonData, err
		}
	} else {
		return jsonData, err
	}
}

func CreateReadableTime(timeNow time.Time) string {
	return fmt.Sprintf(
		"%04d-%02d-%02d @ %02d:%02d:%02d",
		timeNow.Local().Year(),
		timeNow.Local().Month(),
		timeNow.Local().Day(),
		timeNow.Local().Hour(),
		timeNow.Local().Minute(),
		timeNow.Local().Second(),
	)
}

/*
Check for a set of conditions that would result in a bad request from the client.
This will check for both Json and URL Param conditions
*/
func CheckForBadRequst(
	urlParms url.Values,
	jsonError error,
	jsonData map[string]interface{},
	writer http.ResponseWriter,
) {
	if len(urlParms) == 0 && len(jsonData) == 0 {
		http.Error(writer, "Bad request. No data provided", http.StatusBadRequest)
	} else if jsonError != nil {
		http.Error(writer, "Bad request. Check json format", http.StatusBadRequest)
	} else {
		http.Error(writer, "Bad request. Check url encoding or json format", http.StatusBadRequest)
	}
}

func IfKeyExist(currentMap map[string]string, keyValue string) bool {
	for y := 0; y < len(currentMap); y++ {
		_, exists := currentMap[keyValue]
		if exists {
			return true
		}
	}
	return false
}

func SetDamage(damage *types.Damage) {
	damage.DamageGiven.Name = map[string]string{
		"ice":      "ice",
		"bug":      "bug",
		"fire":     "fire",
		"rock":     "rock",
		"dark":     "dark",
		"water":    "water",
		"ghost":    "ghost",
		"grass":    "grass",
		"fairy":    "fairy",
		"steel":    "steel",
		"normal":   "normal",
		"poison":   "poison",
		"ground":   "ground",
		"flying":   "flying",
		"dragon":   "dragon",
		"psychic":  "psychic",
		"electric": "electric",
		"fighting": "fighting",
	}
	damage.DamageGiven.Value = map[string]float32{
		"ice":      1.0,
		"bug":      1.0,
		"fire":     1.0,
		"rock":     1.0,
		"dark":     1.0,
		"water":    1.0,
		"ghost":    1.0,
		"grass":    1.0,
		"fairy":    1.0,
		"steel":    1.0,
		"normal":   1.0,
		"poison":   1.0,
		"ground":   1.0,
		"flying":   1.0,
		"dragon":   1.0,
		"psychic":  1.0,
		"electric": 1.0,
		"fighting": 1.0,
	}
	damage.DamageTaken.Name = map[string]string{
		"ice":      "ice",
		"bug":      "bug",
		"fire":     "fire",
		"rock":     "rock",
		"dark":     "dark",
		"water":    "water",
		"ghost":    "ghost",
		"grass":    "grass",
		"fairy":    "fairy",
		"steel":    "steel",
		"normal":   "normal",
		"poison":   "poison",
		"ground":   "ground",
		"flying":   "flying",
		"dragon":   "dragon",
		"psychic":  "psychic",
		"electric": "electric",
		"fighting": "fighting",
	}
	damage.DamageTaken.Value = map[string]float32{
		"ice":      1.0,
		"bug":      1.0,
		"fire":     1.0,
		"rock":     1.0,
		"dark":     1.0,
		"water":    1.0,
		"ghost":    1.0,
		"grass":    1.0,
		"fairy":    1.0,
		"steel":    1.0,
		"normal":   1.0,
		"poison":   1.0,
		"ground":   1.0,
		"flying":   1.0,
		"dragon":   1.0,
		"psychic":  1.0,
		"electric": 1.0,
		"fighting": 1.0,
	}
}

func GetCurrentFunc() string {
	var pc, _, _, ok = runtime.Caller(1)
	if !ok {
		fmt.Println("Could not get caller information")
		return ""
	}

	var funcName = runtime.FuncForPC(pc).Name()
	return funcName
}

func FindEndOfURL(urlPath string) (string, error) {
	var regex, err = regexp.Compile(`^\/\w+\/`)
	if err != nil {
		LogErr("Error compling regex", err)
		return "", err
	}

	var matches = regex.Split(urlPath, -1)
	if len(matches) <= 1 {
		LogErr("There was an error getting the name of the pokemon picture", err)
		return "", err
	}
	return matches[1], nil
}

func CapFirstLetter(currentString string) string {
	return strings.ToUpper(string(currentString[0])) + string(currentString[1:])
}
