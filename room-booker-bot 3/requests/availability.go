package requests

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/aalsa16/room-booker-bot/utils"
)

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

func GetAvailability(eid string, date string, gid string, client *http.Client) (utils.Rooms, error) {
	form_data := url.Values{
		"lid":       {"2986"},
		"gid":       {gid},
		"eid":       {eid},
		"seat":      {"0"},
		"seatId":    {"0"},
		"zone":      {"0"},
		"start":     {date},
		"end":       {utils.Next_date(date)},
		"pageIndex": {"0"},
		"pageSize":  {"18"},
	}

	req, err := http.NewRequest("POST", "https://carletonu.libcal.com/spaces/availability/grid", strings.NewReader(form_data.Encode()))
	if err != nil {
		return utils.Rooms{}, errors.New("Error creating request.")
	}

	res, err := utils.Client(req, false, client, "")
	if err != nil {
		return utils.Rooms{}, errors.New("Error fetching rooms.")
	}

	defer res.Body.Close()

	bodyText, err := io.ReadAll(res.Body)
	if err != nil {
		return utils.Rooms{}, errors.New("Error reading body.")
	}

	var rooms utils.Rooms
	json.Unmarshal(bodyText, &rooms)

	fmt.Println(rooms)

	return rooms, nil
}
