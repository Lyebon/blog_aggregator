package main

import (
	"context"
	"database/sql"
	"fmt"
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
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerListFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerListFeedFollows))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollowFeed))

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

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("error: user not logged in. Please log in first")
		}
		return handler(s, cmd, user)
	}
}
