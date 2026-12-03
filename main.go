package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"

	"github.com/Lyebon/blog_aggregator/internal/config"
	"github.com/Lyebon/blog_aggregator/internal/database"
)

type state struct {
	cfg *config.Config
	db  database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DbURL)
	if err != nil {
		log.Fatalf("error opening the database: %v", err)
	}

	datab := database.New(db)

	stt := state{
		cfg: &cfg,
		db:  *datab,
	}

	han := make(map[string]func(*state, command) error)
	cmds := commands{
		handler: han,
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerDeleteAll)
	cmds.register("users", handlerListUsers)
	cmds.register("agg", handlerAddFeed)
	cmds.register("addfeed", handlerAddFeeds)
	cmds.register("feeds", handlerListFeeds)
	cmds.register("follow", handlerFollowFeed)
	cmds.register("following", GetFeedFollowsForUser)

	line := os.Args
	if len(line) < 2 {
		log.Fatalf("error: not command enter")
	}

	cmd := command{
		name: line[1],
		args: line[2:],
	}

	err = cmds.run(&stt, cmd)
	if err != nil {
		log.Fatalf("error login: %v", err)
	}
}
