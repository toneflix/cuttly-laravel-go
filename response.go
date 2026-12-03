package cuttly

import "encoding/json"

// BaseResponse is the answer to an edit or delete request.
type BaseResponse struct {
	// Status is the status Cutt.ly returned. 1 means the change was saved.
	Status int `json:"status"`
	// Error is an error message, when Cutt.ly sent one.
	Error string `json:"error,omitempty"`
}

// ShortenResponse is the answer to a shorten request.
type ShortenResponse struct {
	// Status is the status Cutt.ly returned. 7 means the link was shortened.
	Status    int    `json:"status"`
	Date      string `json:"date"`
	Title     string `json:"title"`
	FullLink  string `json:"fullLink"`
	ShortLink string `json:"shortLink"`
}

// StatsResponse holds the click statistics for a shortened link.
type StatsResponse struct {
	Clicks    int    `json:"clicks"`
	Date      string `json:"date"`
	Title     string `json:"title"`
	FullLink  string `json:"fullLink"`
	ShortLink string `json:"shortLink"`
	Facebook  int    `json:"facebook"`
	Twitter   int    `json:"twitter"`
	Linkedin  int    `json:"linkedin"`
	Rest      int    `json:"rest"`
	// Bots, Refs and Devices are kept exactly as Cutt.ly sends them.
	Bots    json.RawMessage `json:"bots,omitempty"`
	Refs    json.RawMessage `json:"refs,omitempty"`
	Devices json.RawMessage `json:"devices,omitempty"`
}
