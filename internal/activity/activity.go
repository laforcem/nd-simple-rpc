// Package activity maps playback events to Discord activity payloads.
package activity

import (
	"time"

	"github.com/laforcem/nd-simple-rpc/internal/event"
)

// maxText is Discord's per-field text limit, in characters.
const maxText = 128

// listeningName is what Discord shows after "Listening to" in the profile.
const listeningName = "Navidrome"

// unknownArtist fills State when the event has no artist; the event carries
// no album artist to fall back on.
const unknownArtist = "Unknown Artist"

// Status selects which track field the compact Discord status shows.
type Status string

const (
	StatusSong   Status = "song"
	StatusArtist Status = "artist"
	StatusAlbum  Status = "album"
)

// status_display_type values: which field Discord shows in the status text.
const (
	statusDisplayState   = 1
	statusDisplayDetails = 2
)

// Timestamps are unix milliseconds.
type Timestamps struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

type Assets struct {
	LargeImage string `json:"large_image,omitempty"`
	LargeText  string `json:"large_text,omitempty"`
}

// Activity is the Discord wire format.
type Activity struct {
	Type              int         `json:"type"`
	Name              string      `json:"name"`
	Details           string      `json:"details,omitempty"`
	State             string      `json:"state,omitempty"`
	Platform          string      `json:"platform"`
	ApplicationID     string      `json:"application_id"`
	StatusDisplayType int         `json:"status_display_type,omitempty"`
	Timestamps        *Timestamps `json:"timestamps,omitempty"`
	Assets            *Assets     `json:"assets,omitempty"`
}

func truncate(s string) string {
	r := []rune(s)
	if len(r) <= maxText {
		return s
	}
	return string(r[:maxText])
}

// Build maps a playback event to the default "Listening to Navidrome"
// activity, with the compact status showing the song.
func Build(ev event.Playback, appID string) Activity {
	return BuildWithStatus(ev, appID, StatusSong)
}

// BuildWithStatus maps a playback event to a "Listening to Navidrome" activity
// whose compact status shows the selected track field.
func BuildWithStatus(ev event.Playback, appID string, status Status) Activity {
	rate := ev.PlaybackRate
	if rate <= 0 {
		rate = 1
	}
	start := ev.Timestamp*1000 - int64(float64(ev.PositionMs)/rate)
	end := start + int64(float64(ev.Track.DurationMs)/rate)
	artist := truncate(ev.Track.Artist)
	if artist == "" {
		artist = unknownArtist
	}
	details := truncate(ev.Track.Title)
	display := statusDisplayDetails
	switch status {
	case StatusArtist:
		display = statusDisplayState
	case StatusAlbum:
		details = truncate(ev.Track.Album)
		if details == "" {
			details = truncate(ev.Track.Title)
		}
	}
	return Activity{
		Type:              2,
		Name:              listeningName,
		Details:           details,
		State:             artist,
		Platform:          "desktop",
		ApplicationID:     appID,
		StatusDisplayType: display,
		Timestamps:        &Timestamps{Start: start, End: end},
		Assets:            &Assets{LargeImage: ev.CoverURL, LargeText: truncate(ev.Track.Album)},
	}
}

// Changed reports whether next differs from prev enough to warrant a Discord update.
// Start/End may drift by up to tolerance without counting as a change.
func Changed(prev, next Activity, tolerance time.Duration) bool {
	if prev.Type != next.Type || prev.Name != next.Name || prev.Details != next.Details ||
		prev.State != next.State || prev.Platform != next.Platform || prev.ApplicationID != next.ApplicationID ||
		prev.StatusDisplayType != next.StatusDisplayType {
		return true
	}
	var pa, na Assets
	if prev.Assets != nil {
		pa = *prev.Assets
	}
	if next.Assets != nil {
		na = *next.Assets
	}
	if pa != na {
		return true
	}
	if (prev.Timestamps == nil) != (next.Timestamps == nil) {
		return true
	}
	if prev.Timestamps == nil {
		return false
	}
	tol := tolerance.Milliseconds()
	return abs(prev.Timestamps.Start-next.Timestamps.Start) > tol ||
		abs(prev.Timestamps.End-next.Timestamps.End) > tol
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
