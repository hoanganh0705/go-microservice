<<<<<<< HEAD
// Package logs is the one way a Pulse service writes its logs.
=======
// package logs is the one way a Pulse service write its logs
>>>>>>> origin/main
package logs

import (
	"io"
	"log/slog"
)

<<<<<<< HEAD
// New returns a JSON logger that puts the service's name on every line.
func New(w io.Writer, service string, level slog.Level) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: utc})
	return slog.New(h).With("service", service)
}

// utc writes each line's time in UTC, to the millisecond.
func utc(groups []string, a slog.Attr) slog.Attr {
=======
// New returns a new logger that puts the service's name on every line
func New(w io.Writer, service string, level slog.Level) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level:level, ReplaceAttr: utc}) // meaning logs are written in JSON, and the time is customed to be in UTC, to the milisecond
	return slog.New(h).With("service", service)
}

// utc writes each line's  time in UTC, to the milisecond
func utc(groups []string, a slog.Attr) slog.Attr {
	// if the attribute is the time, and it's not nested in a group, then format it to UTC with milisecond precision
>>>>>>> origin/main
	if a.Key == slog.TimeKey && len(groups) == 0 {
		a.Value = slog.StringValue(a.Value.Time().UTC().Format("2006-01-02T15:04:05.000Z"))
	}
	return a
}
