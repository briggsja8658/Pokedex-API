package types

type Log struct {
	LogID         int64
	LogType       string
	TimeMilSec    int64
	TimeReadable  string
	SystemMessage string
	CustomMessage string
}
