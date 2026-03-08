package services

import (
	"strconv"
	"time"
)

func parseDatePointer(value string) *time.Time {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil
	}
	return &t
}

func parseYearPointer(value string) *int {
	y, err := strconv.Atoi(value)
	if err != nil {
		return nil
	}
	return &y
}
