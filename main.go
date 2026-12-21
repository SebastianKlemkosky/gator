package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/sebastianklemkosky/gator/internal/config"
	"github.com/sebastianklemkosky/gator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

func main() {
	appConfig, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	dbURL := appConfig.DatabaseURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("error opening database: %v", err)
	}

	q := database.New(db)
	s := &state{
		cfg: &appConfig,
		db:  q,
	}

	cmds := &commands{
		registeredCommands: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerListUsers)
	if len(os.Args) < 2 {
		log.Fatal("Not enough arguments")

	}
	cmd := command{
		name: os.Args[1],
		args: os.Args[2:],
	}
	err = cmds.run(s, cmd)
	if err != nil {
		log.Fatalf("error running: %v", err)
	}
}
