package api

import "fmt"

type Error struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (err *Error) Error() string {
	return fmt.Sprintf("code: %s, status: %d, message: %s", err.Code, err.Status, err.Message)
}
