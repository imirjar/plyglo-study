package config

import (
	"flag"
	"log"
	"os"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Port   string `env:"PORT" envDefault:":6060"`
	DBConn string `env:"DB_CONN" envDefault:"postgresql://plyglo:plyglo@localhost:5432/plyglo?sslmode=disable"`
}

func New() *Config {
	cfg := Config{}

	if err := cfg.readEnv(); err != nil {
		log.Print(err)
		return nil
	}

	if err := cfg.readFlags(); err != nil {
		log.Print(err)
		return nil
	}

	return &cfg
}

func (cfg *Config) readEnv() error {
	err := env.Parse(cfg)
	if err != nil {
		log.Printf("%+v\n", err)
	}
	return err
}

func (cfg *Config) readFlags() error {
	fs := flag.NewFlagSet("plyglo-study", flag.ContinueOnError)
	fs.StringVar(&cfg.Port, "p", cfg.Port, "server port")
	fs.StringVar(&cfg.DBConn, "b", cfg.DBConn, "database connection string")

	err := fs.Parse(os.Args[1:])
	if err != nil {
		log.Printf("%+v\n", err)
	}
	return err
}
