package config

import "os"

type Connfig struct {
	Port string
}

func Load() Connfig {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return Connfig{Port: ":" + port}
}