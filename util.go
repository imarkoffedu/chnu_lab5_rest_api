package main

import (
	"errors"
	"strconv"
)

func parseID(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty id")
	}
	return strconv.Atoi(s)
}
