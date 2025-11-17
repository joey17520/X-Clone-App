package config

import (
	"log"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

type Env struct {
	PORT             string `env:"PORT,required"`
	MONGO_URI        string `env:"MONGO_URI,required"`
	MONGO_DATABASE   string `env:"MONGO_DATABASE,required"`
	CLERK_SECRET_KEY string `env:"CLERK_SECRET_KEY,required"`
	GIN_MODE         string `env:"GIN_MODE,required"`

	OSS_REGION            string `env:"OSS_REGION,required"`
	OSS_ACCESS_KEY_ID     string `env:"OSS_ACCESS_KEY_ID,required"`
	OSS_ACCESS_KEY_SECRET string `env:"OSS_ACCESS_KEY_SECRET,required"`
	OSS_BUCKET            string `env:"OSS_BUCKET,required"`
}

func EnvConfig() *Env {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Unable to load .env file: %e", err)
	}
	envConfig := &Env{}

	if err := env.Parse(envConfig); err != nil {
		log.Fatalf("Unable to parse environment variables: %e", err)
	}

	return envConfig
}
