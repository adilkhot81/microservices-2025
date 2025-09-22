package config

import "os"

type AppConfig struct {
	MONGODBCONN string
	PORT        string
	DB_NAME     string
	COLLECTION  string
}

func LoadConfig() AppConfig {
	return AppConfig{
		MONGODBCONN: os.Getenv("MONGODBCONN"),
		PORT:        os.Getenv("PORT"),
		DB_NAME:     os.Getenv("DB_NAME"),
		COLLECTION:  os.Getenv("COLLECTION"),
	}
}
