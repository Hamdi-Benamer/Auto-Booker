package requests

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/aalsa16/room-booker-bot/utils"
)

type Add_times struct {
	Option_checksum string
	First_end       string
	End             string
	Checksum        string
	ID              string
}

func generateRandomBoundary() (string, error) {
	bytes := make([]byte, 8)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return "WebKitFormBoundary" + hex.EncodeToString(bytes), nil
}

func add_times(eid string, start string, checksum string, gid string, time int64, start_date string, client *http.Client) (*Add_times, error) {
	form_data := url.Values{
		"add[eid]":      {eid},
		"add[gid]":      {gid},
		"add[lid]":      {"2986"},
		"add[start]":    {utils.Format_time(start)},
		"add[checksum]": {checksum},
		"lid":           {"2986"},
		"gid":           {gid},
		"start":         {start_date},
		"end":           {utils.Next_date(start_date)},
	}

	req, err := http.NewRequest("POST", "https://carletonu.libcal.com/spaces/availability/booking/add", strings.NewReader(form_data.Encode()))
	if err != nil {
		return &Add_times{}, err
	}

	res, err := utils.Client(req, false, client, "")
	if err != nil {
		return &Add_times{}, err
	}

	defer res.Body.Close()

	bodyText, err := io.ReadAll(res.Body)
	if err != nil {
		return &Add_times{}, err
	}

	var add utils.Add
	json.Unmarshal(bodyText, &add)

	option_checksum := add.Bookings[0].OptionChecksums[time-1]
	first_end := add.Bookings[0].End
	end := add.Bookings[0].Options[time-1]
	checksum = add.Bookings[0].Checksum
	id := add.Bookings[0].ID

	return &Add_times{
		Option_checksum: option_checksum,
		First_end:       first_end,
		End:             end,
		Checksum:        checksum,
		ID:              strconv.Itoa(id),
	}, nil
}

func add_end_time(added_time *Add_times, eid string, gid string, start string, start_date string, client *http.Client) (*Add_times, error) {
	form_data := url.Values{
		"update[id]":            {added_time.ID},
		"update[checksum]":      {added_time.Option_checksum},
		"update[end]":           {added_time.End},
		"lid":                   {"2986"},
		"gid":                   {gid},
		"start":                 {start_date},
		"end":                   {utils.Next_date(start_date)},
		"bookings[0][id]":       {added_time.ID},
		"bookings[0][eid]":      {eid},
		"bookings[0][seat_id]":  {"0"},
		"bookings[0][gid]":      {gid},
		"bookings[0][lid]":      {"2986"},
		"bookings[0][start]":    {utils.Format_time(start)},
		"bookings[0][end]":      {utils.Format_time(added_time.First_end)},
		"bookings[0][checksum]": {added_time.Checksum},
	}

	req, err := http.NewRequest("POST", "https://carletonu.libcal.com/spaces/availability/booking/add", strings.NewReader(form_data.Encode()))
	if err != nil {
		return &Add_times{}, err
	}

	res, err := utils.Client(req, false, client, "")
	if err != nil {
		return &Add_times{}, err
	}

	defer res.Body.Close()

	bodyText, err := io.ReadAll(res.Body)
	if err != nil {
		return &Add_times{}, err
	}

	var add utils.Add
	json.Unmarshal(bodyText, &add)

	new_end := add.Bookings[0].End
	new_checksum := add.Bookings[0].Checksum

	return &Add_times{
		Checksum: new_checksum,
		End:      new_end,
		ID:       added_time.ID,
	}, nil
}

func set_times(eid string, checksum string, start string, end string, gid string, id string, client *http.Client) (string, error) {
	form_data := url.Values{
		"patron":                {""},
		"patronHash":            {""},
		"bookings[0][id]":       {id},
		"bookings[0][eid]":      {eid},
		"bookings[0][seat_id]":  {"0"},
		"bookings[0][gid]":      {gid},
		"bookings[0][lid]":      {"2986"},
		"bookings[0][start]":    {utils.Format_time(start)},
		"bookings[0][end]":      {utils.Format_time(end)},
		"bookings[0][checksum]": {checksum},
	}

	req, err := http.NewRequest("POST", "https://carletonu.libcal.com/ajax/space/times", strings.NewReader(form_data.Encode()))
	if err != nil {
		return "", err
	}

	res, err := utils.Client(req, false, client, "")
	if err != nil {
		return "", err
	}

	defer res.Body.Close()

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return "", err
	}

	input := doc.Find("#session")

	value := input.AttrOr("value", "")

	return value, nil
}

func book_room(session string, eid string, start string, end string, checksum string, gid string, id string, first_name string, last_name string, email string, client *http.Client) (string, error) {
	webkit, _ := generateRandomBoundary()

	var data = strings.NewReader("------" + webkit + "\r\nContent-Disposition: form-data; name=\"session\"\r\n\r\n" + session + "\r\n------" + webkit + "\r\nContent-Disposition: form-data; name=\"fname\"\r\n\r\n" + first_name + "\r\n------" + webkit + "\r\nContent-Disposition: form-data; name=\"lname\"\r\n\r\n" + last_name + "\r\n------" + webkit + "\r\nContent-Disposition: form-data; name=\"email\"\r\n\r\n" + email + "\r\n------" + webkit + "\r\nContent-Disposition: form-data; name=\"bookings\"\r\n\r\n[{\"id\":" + id + ",\"eid\":" + eid + ",\"seat_id\":0,\"gid\":" + gid + ",\"lid\":2986,\"start\":\"" + utils.Format_time(start) + "\",\"end\":\"" + utils.Format_time(end) + "\",\"checksum\":\"" + checksum + "\"}]\r\n------" + webkit + "\r\nContent-Disposition: form-data; name=\"returnUrl\"\r\n\r\n/spaces?lid=2986&gid=" + gid + "&c=0\r\n------" + webkit + "\r\nContent-Disposition: form-data; name=\"pickupHolds\"\r\n\r\n\r\n------" + webkit + "\r\nContent-Disposition: form-data; name=\"method\"\r\n\r\n11\r\n------" + webkit + "--\r\n")

	req, err := http.NewRequest("POST", "https://carletonu.libcal.com/ajax/space/book", data)
	if err != nil {
		return "", err
	}

	res, err := utils.Client(req, true, client, webkit)
	if err != nil {
		return "", err
	}

	defer res.Body.Close()

	bodyText, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	var response utils.BookResponse
	json.Unmarshal(bodyText, &response)

	if strings.Contains(response.HTML, "success-title") {
		return response.BookID, nil
	} else {
		return "", errors.New("Did not receive successful response body.")
	}
}
