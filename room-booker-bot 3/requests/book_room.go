package requests

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aalsa16/room-booker-bot/utils"
)

func Wait_book(params *utils.BookingRequest) (string, error) {
	client := &http.Client{}
	gid := getFloorGid(params.Floor)
	eid_int := utils.Get_room_id(params.RoomID)
	eid_str := strconv.Itoa(eid_int)

	next_week := utils.Next_week()
	date_time := fmt.Sprintf("%s %s", next_week, params.From)

	var rooms utils.Rooms
	for {
		res, err := GetAvailability(eid_str, next_week, gid, client)
		if err != nil {
			return "", err
		}

		if len(res.Slots) > 1 {
			fmt.Printf("updated %s\n", params.ID)
			rooms = res
			break
		}

		fmt.Printf("not updated %s\n", params.ID)

		time.Sleep(500 * time.Millisecond)
	}

	var checksum string
	for _, i := range rooms.Slots {
		if eid_int == i.ItemID {
			if i.Start == date_time && i.ClassName == "" {
				checksum = i.Checksum

				break
			}
		}
	}

	if checksum == "" {
		return "", errors.New("Room checksum not found")
	}

	added_start_time, err := add_times(eid_str, date_time, checksum, gid, params.To, next_week, client)
	if err != nil {
		return "", err
	}

	added_end_time, err := add_end_time(added_start_time, eid_str, gid, date_time, next_week, client)
	if err != nil {
		return "", err
	}

	session, err := set_times(eid_str, added_end_time.Checksum, date_time, added_end_time.End, gid, added_end_time.ID, client)
	if err != nil {
		return "", err
	}

	split_name := strings.Split(params.FullName, " ")
	first_name := split_name[0]
	last_name := split_name[1]

	res, err := book_room(session, eid_str, date_time, added_end_time.End, added_end_time.Checksum, gid, added_end_time.ID, first_name, last_name, params.Email, client)
	if err != nil {
		return "", err
	}

	return res, nil
}

func Book(params utils.BookCommandArgs) (string, error) {
	client := &http.Client{}
	gid := getFloorGid(params.Floor)

	rooms, err := GetAvailability("-1", params.Date, gid, client)
	if err != nil {
		return "", err
	}

	var eid string
	var start string
	for _, i := range rooms.Slots {
		if i.Checksum == params.Checksum {
			eid = strconv.Itoa(i.ItemID)
			start = i.Start

			break
		}
	}

	start_date := strings.Split(start, " ")[0]
	fmt.Println(start_date)

	added_start_time, err := add_times(eid, start, params.Checksum, gid, params.Time, start_date, client)
	if err != nil {
		return "", err
	}

	added_end_time, err := add_end_time(added_start_time, eid, gid, start, start_date, client)
	if err != nil {
		return "", err
	}

	session, err := set_times(eid, added_end_time.Checksum, start, added_end_time.End, gid, added_end_time.ID, client)
	if err != nil {
		return "", err
	}

	res, err := book_room(session, eid, start, added_end_time.End, added_end_time.Checksum, gid, added_end_time.ID, params.First_name, params.Last_name, params.Email, client)
	if err != nil {
		return "", err
	}

	return res, nil
}
