package commands

import (
	"fmt"
	"log"
	"strings"

	"github.com/aalsa16/room-booker-bot/requests"
	"github.com/aalsa16/room-booker-bot/utils"
	"github.com/bwmarrin/discordgo"
)

func BookCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "book",
		Description: "Book a specific room during a specific time",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "date",
				Description: "Enter a date in the format of YYYY-MM-DD",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "checksum",
				Description: "Enter checksum",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "time",
				Description: "Enter how long to book the room for (1 = 30mins)",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "floor",
				Description: "Enter what floor the room is on",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "full_name",
				Description: "Enter your full name",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "email",
				Description: "Enter your carleton cmail",
				Required:    true,
			},
		},
	}
}

func HandleBookCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	var date string
	var checksum string
	var time int64
	var floor string
	var full_name string
	var email string

	if len(i.ApplicationCommandData().Options) > 0 {
		date = i.ApplicationCommandData().Options[0].StringValue()
		checksum = i.ApplicationCommandData().Options[1].StringValue()
		time = i.ApplicationCommandData().Options[2].IntValue()
		floor = i.ApplicationCommandData().Options[3].StringValue()
		full_name = i.ApplicationCommandData().Options[4].StringValue()
		email = i.ApplicationCommandData().Options[5].StringValue()
	}

	split_name := strings.Split(full_name, " ")
	first_name := split_name[0]
	last_name := split_name[1]

	params := utils.BookCommandArgs{
		Date:       date,
		Checksum:   checksum,
		Time:       time,
		Floor:      floor,
		First_name: first_name,
		Last_name:  last_name,
		Email:      email,
	}

	var embed *discordgo.MessageEmbed
	res, err := requests.Book(params)
	if err != nil {
		embed = &discordgo.MessageEmbed{
			Title:       "Error while booking room",
			Description: fmt.Sprintf("```%s```", err),
			Color:       0xff0000,
		}
	} else {
		embed = &discordgo.MessageEmbed{
			Title:       fmt.Sprintf("Successfully booked room"),
			Description: fmt.Sprintf("```%s```", res),
			Color:       0x00ff00,
		}
	}

	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{embed},
		},
	})

	if err != nil {
		log.Printf("Error sending embed: %v", err)
	}
}
