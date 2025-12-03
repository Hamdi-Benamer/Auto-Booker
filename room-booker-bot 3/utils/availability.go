package utils

import (
	"fmt"
	"strings"
)

func AvailableTimeToString(rooms *Rooms) string {
	if len(rooms.Slots) == 0 {
		return "No available rooms found"
	}

	var builder strings.Builder
	i := 0

	for i < len(rooms.Slots) {
		room := rooms.Slots[i]

		if room.ClassName == "" {
			start := room.Start
			id := room.ItemID
			checksum := room.Checksum
			end := room.End

			for i++; i < len(rooms.Slots); i++ {
				nextRoom := rooms.Slots[i]

				if nextRoom.ItemID != id || nextRoom.ClassName != "" {
					break
				}

				end = nextRoom.End
			}

			fmt.Fprintf(&builder, "%s to %s | %s | %s\n", start, end, Get_room_name(id), checksum)
		} else {
			i++
		}
	}

	if builder.Len() == 0 {
		return "No available rooms found"
	}

	return builder.String()
}
