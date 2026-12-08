package phonenumber

import (
	"errors"
	"strings"
)
// Validate number
func Number(phoneNumber string) (string, error) {
	var correctNumber string
	for i, v := range phoneNumber {
		if !(v <= '9' && v >= '0') && v != '(' && !(v == '+' && i == 0) && v != '.' && v != '-' && v != ')' && v != ' ' {
			return "", errors.New("Not valid phone number")
		}
	}
	replacer := strings.NewReplacer("(", "", "+", "", "-", "", ".", "", ")", "", " ", "")
	correctNumber = replacer.Replace(phoneNumber)
	if len(correctNumber) == 11 && correctNumber[0] == '1' {
		correctNumber = strings.Replace(correctNumber, "1", "", 1)
	}
	if len(correctNumber) == 10 {
		if correctNumber[0] < '2' || correctNumber[3] < '2' {
			return "", errors.New("Not valid phone number")
		}
		return correctNumber, nil
	}
	return "", errors.New("Not valid phone number")
}

// Get Area code
func AreaCode(phoneNumber string) (string, error) {
	correctNumber, err := Number((phoneNumber))
	if err != nil {
		return "", err
	}
	return correctNumber[0:3], nil
}

// Return in necesary format
func Format(phoneNumber string) (string, error) {
	correctNumber, err := Number((phoneNumber))
	if err != nil {
		return "", err
	}
	return "(" + correctNumber[0:3] + ") " + correctNumber[3:6] + "-" + correctNumber[6:], nil
}

/*
// Validate number
func Number(phoneNumber string) (string, error) {
	var correctNumber string
	for i, v := range phoneNumber {
		if !(v <= '9' && v >= '0') && v != '(' && !(v == '+' && i == 0) && v != '.' && v != '-' && v != ')' && v != ' ' {
			return "", errors.New("Not valid phone number")
		}
	}
	replacer := strings.NewReplacer("(", "", "+", "", "-", "", ".", "", ")", "", " ", "")
	correctNumber = replacer.Replace(phoneNumber)
	if len(correctNumber) == 11 && correctNumber[0] == '1' {
		correctNumber = strings.Replace(correctNumber, "1", "", 1)
	}
	if len(correctNumber) == 10 {
		if correctNumber[0] < '2' || correctNumber[3] < '2' {
			return "", errors.New("Not valid phone number")
		}
		return correctNumber, nil
	}
	return "", errors.New("Not valid phone number")
}

// Get Area code
func AreaCode(phoneNumber string) (string, error) {
	correctNumber, err := Number((phoneNumber))
	if err != nil {
		return "", err
	}
	return correctNumber[0:3], nil
}

// Return in necesary format
func Format(phoneNumber string) (string, error) {
	correctNumber, err := Number((phoneNumber))
	if err != nil {
		return "", err
	}
	return "(" + correctNumber[0:3] + ") " + correctNumber[3:6] + "-" + correctNumber[6:], nil
}
*/