package utils

type Rooms struct {
	Slots []struct {
		Start     string `json:"start"`
		End       string `json:"end"`
		ItemID    int    `json:"itemId"`
		Checksum  string `json:"checksum"`
		ClassName string `json:"className,omitempty"`
	} `json:"slots"`
	Bookings            []any `json:"bookings"`
	IsPreCreatedBooking bool  `json:"isPreCreatedBooking"`
	WindowEnd           bool  `json:"windowEnd"`
}

type Add struct {
	Bookings []struct {
		ID              int      `json:"id"`
		Eid             int      `json:"eid"`
		SeatID          int      `json:"seat_id"`
		Gid             int      `json:"gid"`
		Lid             int      `json:"lid"`
		Start           string   `json:"start"`
		End             string   `json:"end"`
		Checksum        string   `json:"checksum"`
		Options         []string `json:"options"`
		OptionSelected  int      `json:"optionSelected"`
		OptionChecksums []string `json:"optionChecksums"`
		Cost            int      `json:"cost"`
	} `json:"bookings"`
	GridUpdateData struct {
		ItemID    int    `json:"itemId"`
		DateStart string `json:"dateStart"`
		DateEnd   string `json:"dateEnd"`
		GridData  []struct {
			Start     string `json:"start"`
			ClassName string `json:"className"`
		} `json:"gridData"`
	} `json:"gridUpdateData"`
	LimitIssues any `json:"limitIssues"`
}

type BookResponse struct {
	BookID      string `json:"bookId"`
	HTML        string `json:"html"`
	BookingCost int    `json:"bookingCost"`
}

type BookCommandArgs struct {
	Date       string
	Checksum   string
	Time       int64
	Floor      string
	First_name string
	Last_name  string
	Email      string
}

type BookingRequest struct {
	ID           string
	From         string
	To           int64
	RoomID       string
	Floor        string
	FullName     string
	Email        string
	IsCancelled  bool
	Cancellation chan struct{}
}
