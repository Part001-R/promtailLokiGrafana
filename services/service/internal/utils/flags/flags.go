package flags

import (
	"flag"
	"os"
)

type Flags struct {
	RunAddress  string
	DatabaseURI string
	LogLevel    string
}

func ParseFlags() Flags {

	var flags = Flags{}

	flag.StringVar(&flags.RunAddress, "a", ":8888", "адрес и порт сервера")
	flag.StringVar(&flags.DatabaseURI, "d", "", "адрес подключения к БД")
	flag.StringVar(&flags.LogLevel, "l", "debug", "уровень логирования")

	flag.Parse()

	if envValue := os.Getenv("RUN_ADDRESS"); envValue != "" {
		flags.RunAddress = envValue
	}
	if envValue := os.Getenv("DATABASE_URI"); envValue != "" {
		flags.DatabaseURI = envValue
	}
	if envValue := os.Getenv("LOG_LEVEL"); envValue != "" {
		flags.LogLevel = envValue
	}

	return flags
}
