package main

import (
	"log"

	"github.com/aalsa16/room-booker-bot/commands"
	"github.com/bwmarrin/discordgo"
)

const (
	grayColor  = "\033[90m"
	resetColor = "\033[0m"
)

func registerSlashCommands(s *discordgo.Session) {
	appCommands := []*discordgo.ApplicationCommand{
		commands.RoomsCommand(),
		commands.BookCommand(),
		commands.WaitBookCommand(),
		commands.CancelCommand(),
	}

	for _, cmd := range appCommands {
		AddCommand(s, cmd)
	}

	s.AddHandler(interactionHandler)
}

func AddCommand(s *discordgo.Session, cmd *discordgo.ApplicationCommand) {
	_, err := s.ApplicationCommandCreate(s.State.User.ID, "", cmd)
	if err != nil {
		log.Printf("Error creating global application command %s: %v", cmd.Name, err)
	} else {
		log.Printf("%sRegistered global slash command: %s%s", grayColor, cmd.Name, resetColor)
	}
}

func interactionHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	commandName := i.ApplicationCommandData().Name

	switch commandName {
	case "rooms":
		commands.HandleRoomsCommand(s, i)
	case "book":
		commands.HandleBookCommand(s, i)
	case "wait_book":
		commands.HandleWaitBookCommand(s, i)
	case "cancel":
		commands.HandleCancelCommand(s, i)
	default:
		log.Printf("Unknown command: %s", commandName)
	}
}
