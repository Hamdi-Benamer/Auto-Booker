package commands

import (
	"fmt"
	"log"
	"time"

	"github.com/aalsa16/room-booker-bot/requests"
	"github.com/aalsa16/room-booker-bot/utils"
	"github.com/bwmarrin/discordgo"
	"github.com/google/uuid"
)

var bookings = make(map[string]*utils.BookingRequest)

func WaitBookCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "wait_book",
		Description: "Book a room the next week once live",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "from",
				Description: "Enter the time to book the room from",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "to",
				Description: "Enter how long you'd like to book the room for (1 = 30mins)",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "room_id",
				Description: "Enter the room id",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "floor",
				Description: "Enter the floor that the room is on",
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

func CancelCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "cancel",
		Description: "Cancel a task",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "id",
				Description: "Enter the id of the task to cancel",
				Required:    true,
			},
		},
	}
}

func calculateDurationUntil12AM() time.Duration {
	estLocation, _ := time.LoadLocation("America/New_York")

	now := time.Now().In(estLocation)
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, estLocation)

	durationUntil12AM := midnight.Add(24 * time.Hour).Add(-60 * time.Second).Sub(now)

	return durationUntil12AM
}

func startBooking(booking *utils.BookingRequest, s *discordgo.Session, i *discordgo.InteractionCreate) {
	durationUntil12AM := calculateDurationUntil12AM()

	timer := time.NewTimer(durationUntil12AM)

	select {
	case <-timer.C:
		if !booking.IsCancelled {
			fmt.Printf("starting %s", booking.ID)

			_, err := requests.Wait_book(booking)

			if err != nil {
				s.ChannelMessageSend(i.ChannelID, fmt.Sprintf("<@%s> Error while booking your room: ```%s```", i.Member.User.ID, err.Error()))
			} else {
				s.ChannelMessageSend(i.ChannelID, fmt.Sprintf("<@%s> Successfully booked room: ```%s```", i.Member.User.ID, booking.ID))
			}
		}

		remove(booking)

		return
	case <-booking.Cancellation:
		fmt.Println("Booking was cancelled")

		return
	}
}

func remove(booking *utils.BookingRequest) {
	close(booking.Cancellation)
	delete(bookings, booking.ID)
}

func cancelBooking(bookingID string, s *discordgo.Session, i *discordgo.InteractionCreate) {
	if booking, exists := bookings[bookingID]; exists {
		booking.IsCancelled = true
		remove(booking)

		var embed *discordgo.MessageEmbed
		embed = &discordgo.MessageEmbed{
			Title:       fmt.Sprintf("Booking was cancelled"),
			Description: fmt.Sprintf("```Cancelled booking %s```", bookingID),
			Color:       0x00ff00,
		}

		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Embeds: []*discordgo.MessageEmbed{embed},
			},
		})

		if err != nil {
			log.Printf("Error sending embed: %v", err)
		}
	} else {
		var embed *discordgo.MessageEmbed
		embed = &discordgo.MessageEmbed{
			Title:       "Error while booking room",
			Description: fmt.Sprintf("```Your booking id does not exist: %s```", bookingID),
			Color:       0xff0000,
		}

		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Embeds: []*discordgo.MessageEmbed{embed},
			},
		})

		if err != nil {
			log.Printf("Error sending embed: %v", err)
		}
	}
}

func HandleCancelCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	var id string

	if len(i.ApplicationCommandData().Options) > 0 {
		id = i.ApplicationCommandData().Options[0].StringValue()
	}

	cancelBooking(id, s, i)
}

func HandleWaitBookCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	var from string
	var to int64
	var room_id string
	var floor string
	var full_name string
	var email string

	if len(i.ApplicationCommandData().Options) > 0 {
		from = i.ApplicationCommandData().Options[0].StringValue()
		to = i.ApplicationCommandData().Options[1].IntValue()
		room_id = i.ApplicationCommandData().Options[2].StringValue()
		floor = i.ApplicationCommandData().Options[3].StringValue()
		full_name = i.ApplicationCommandData().Options[4].StringValue()
		email = i.ApplicationCommandData().Options[5].StringValue()
	}

	// create goroutine
	id := uuid.New().String()

	bookingRequest := utils.BookingRequest{
		ID:           id,
		From:         from,
		To:           to,
		RoomID:       room_id,
		Floor:        floor,
		FullName:     full_name,
		Email:        email,
		IsCancelled:  false,
		Cancellation: make(chan struct{}),
	}

	bookings[id] = &bookingRequest

	go startBooking(bookings[id], s, i)

	var embed *discordgo.MessageEmbed
	embed = &discordgo.MessageEmbed{
		Title:       fmt.Sprintf("Scheduled task for 12am"),
		Description: fmt.Sprintf("```Your booking id is: %s```", id),
		Color:       0x00ff00,
	}

	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{embed},
		},
	})

	if err != nil {
		log.Printf("Error sending embed: %v", err)
	}
}
