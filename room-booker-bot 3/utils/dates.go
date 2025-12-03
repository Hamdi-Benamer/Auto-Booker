package utils

import (
	"fmt"
	"time"
)

func Format_time(timeString string) string {
	parsedTime, err := time.Parse("2006-01-02 15:04:05", timeString)
	if err != nil {
		fmt.Println("Error parsing time:", err)
	}

	formattedTime := parsedTime.Format("2006-01-02 15:04")

	return formattedTime
}

func Current_date() string {
	currentDate := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	return currentDate
}

func Next_date(date string) string {
	parsedTime, err := time.Parse("2006-01-02", date)
	if err != nil {
		fmt.Println("Error parsing time:", err)
	}

	currentTime := parsedTime.AddDate(0, 0, 1)

	nextDayString := currentTime.Format("2006-01-02")

	return nextDayString
}

func Next_week() string {
	currentTime := time.Now().AddDate(0, 0, 7)

	nextDayString := currentTime.Format("2006-01-02")

	return nextDayString
}
