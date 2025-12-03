package commands

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/aalsa16/room-booker-bot/requests"
	"github.com/aalsa16/room-booker-bot/utils"
	"github.com/bwmarrin/discordgo"
)

func RoomsCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "rooms",
		Description: "View available rooms on a certain date",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "date",
				Description: "Enter a date in the format of YYYY-MM-DD",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "floor",
				Description: "Enter which floor to check",
				Required:    true,
			},
		},
	}
}

func getFloorGid(floor string) string {
	var gid string
	switch floor {
	case "2":
		fallthrough
	case "4":
		gid = "6598"
	case "3":
		fallthrough
	case "5":
		gid = "6597"
	default:
		gid = "0"
	}

	return gid
}

func HandleRoomsCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	var floor string
	var date string
	if len(i.ApplicationCommandData().Options) > 0 {
		date = i.ApplicationCommandData().Options[0].StringValue()
		floor = i.ApplicationCommandData().Options[1].StringValue()
	}

	startTime := time.Now()
	rooms, err := requests.GetAvailability("-1", date, getFloorGid(floor), &http.Client{})
	endTime := time.Now()

	elapsedTime := endTime.Sub(startTime)
	fmt.Printf("Function took %s to execute\n", elapsedTime)

	if err != nil {
		log.Printf("Error sending embed: %v", err)
	}

	avail := utils.AvailableTimeToString(&rooms)

	embed := &discordgo.MessageEmbed{
		Title:       fmt.Sprintf("Available rooms on %s", date),
		Description: fmt.Sprintf("```%s```", avail),
		Color:       0x00ff00, // Green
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
