package main

import (
	"fmt"
	"time"
	"context"

	"github.com/google/uuid"
	"github.com/Lyebon/blog_aggregator/internal/database"
)

func handlerLogin(s *state, cmd command) error{
	if len(cmd.args) == 0 {
		return fmt.Errorf("error: not username pass")
	}
	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("User name %v was set", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error{
	if len(cmd.args) == 0 {
		return fmt.Errorf("error: not username pass")
	}
	userParams := database.CreateUserParams{
		ID: 		uuid.New(),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Name:		cmd.args[0],
	}
	_, err := database.CreateUser(context.Background(), userParams)
	if err != nil {
		return err
	}
	
	err = s.cfg.SetUser(cmd.args[0])
	if err != nil{
		return nil
	}
	fmt.Printf("User name %v was set", cmd.args[0])
	return err
}