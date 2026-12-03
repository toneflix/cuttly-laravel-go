package cuttly

import (
	"encoding/json"
	"errors"
)

// ErrInvalidAPIKey matches, with errors.Is, every error caused by a missing
// or rejected API key (InvalidApiKeyException in PHP).
var ErrInvalidAPIKey = errors.New("cuttly: invalid api key")

// Error is an error answer from Cutt.ly (FailedRequestException in PHP).
// Code is 400 for a known Cutt.ly status and 1 when the answer wasn't JSON.
type Error struct {
	Message    string
	Code       int
	InvalidKey bool
}

func (e *Error) Error() string {
	return e.Message
}

// Is reports whether the error is [ErrInvalidAPIKey].
func (e *Error) Is(target error) bool {
	return target == ErrInvalidAPIKey && e.InvalidKey
}

type operation int

const (
	opShorten operation = iota
	opEdit
	opStats
)

func failed(message string, code int) *Error {
	return &Error{Message: message, Code: code}
}

func invalidKey(message string) *Error {
	return &Error{Message: message, Code: 400, InvalidKey: true}
}

// toInt reads a JSON number, or a string holding one.
func toInt(value any) (int, bool) {
	switch v := value.(type) {
	case float64:
		return int(v), true
	case json.Number:
		n, err := v.Int64()
		return int(n), err == nil
	case string:
		var n int
		err := json.Unmarshal([]byte(v), &n)
		return n, err == nil
	}

	return 0, false
}

func field(data any, keys ...string) (any, bool) {
	for _, key := range keys {
		object, ok := data.(map[string]any)
		if !ok {
			return nil, false
		}

		if data, ok = object[key]; !ok {
			return nil, false
		}
	}

	return data, true
}

func intField(data any, keys ...string) (int, bool) {
	value, ok := field(data, keys...)
	if !ok {
		return 0, false
	}

	return toInt(value)
}

// fromBody turns an error body from Cutt.ly into an error, as the PHP
// package's Thrower does.
func fromBody(op operation, body string) error {
	var data any
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		return failed(body, 1)
	}

	status := 0
	switch op {
	case opShorten:
		if _, ok := field(data, "auth"); ok {
			status = 4
		} else if code, ok := intField(data, "code"); ok {
			status = code
		} else if code, ok := intField(data, "url", "status"); ok {
			status = code
		}
	case opEdit:
		if code, ok := intField(data, "code"); ok {
			status = code
		} else if code, ok := intField(data, "status"); ok {
			status = code
		}
	case opStats:
		status, _ = intField(data, "status")
	}

	if err := fromStatus(op, status); err != nil {
		return err
	}

	return failed(body, 400)
}

// fromStatus returns the error for a Cutt.ly status code, or nil when the
// code is unknown.
func fromStatus(op operation, status int) *Error {
	switch op {
	case opShorten:
		switch status {
		case 1:
			return failed("The link you provided has already been shortened.", 400)
		case 2:
			return failed("The link you provided is not a link.", 400)
		case 3:
			return failed("The preferred link name you provided is already taken.", 400)
		case 4:
			return invalidKey("Invalid api key provided.")
		case 5:
			return failed("The link you provided includes invalid characters", 400)
		case 6:
			return failed("The link you provided is from a blocked domain.", 400)
		case 8:
			return failed("You have reached your monthly link limit, please Upgrade.", 400)
		}
	case opEdit:
		switch status {
		case 2:
			return failed("Could not save in database.", 400)
		case 3:
			return failed("The url does not exist or you do not own it.", 400)
		case 4:
			return failed("The url didn't pass the validation.", 400)
		}
	case opStats:
		switch status {
		case 0:
			return failed("This shortened link does not exist.", 400)
		case 2:
			return invalidKey("Invalid api key provided.")
		}
	}

	return nil
}
