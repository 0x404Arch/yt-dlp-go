package ytdlp

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidVideoID is returned when the input is neither a video ID nor a recognised YouTube URL.
	ErrInvalidVideoID = errors.New("ytdlp: invalid video ID or URL")
	// ErrNoFormats is returned when no client yielded a directly playable format.
	ErrNoFormats = errors.New("ytdlp: no downloadable formats found")
	// ErrCiphered is returned when a Format has no direct URL (signature cipher not supported).
	ErrCiphered = errors.New("ytdlp: format requires signature deciphering, which is not supported")
)

// PlayabilityError reports that YouTube refused to serve the video
// (private, age-restricted, region-locked, bot check, ...).
type PlayabilityError struct {
	Client string // InnerTube client that received the answer
	Status string // e.g. "LOGIN_REQUIRED", "UNPLAYABLE", "ERROR"
	Reason string // human readable reason from YouTube
}

func (e *PlayabilityError) Error() string {
	return fmt.Sprintf("ytdlp: video not playable via %s client (%s): %s", e.Client, e.Status, e.Reason)
}

// HTTPError reports an unexpected HTTP status code.
type HTTPError struct {
	StatusCode int
	URL        string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("ytdlp: unexpected HTTP status %d from %s", e.StatusCode, e.URL)
}
