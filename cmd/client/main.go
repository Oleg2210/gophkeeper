package main

import "github.com/Oleg2210/gophkeeper/internal/client/command"

// BuildVersion и BuildDate заполняются через ldflags при сборке.
// Значения подставляются во время сборки через go build -ldflags.
var (
	BuildVersion = "N/A"
	BuildDate    = "N/A"
)

func main() {
	command.Execute(BuildVersion, BuildDate)
}
