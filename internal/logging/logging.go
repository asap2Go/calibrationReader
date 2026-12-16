// Package logging holds what the packages of this module share about their
// loggers: the logger that takes nothing, which every package has until the
// program that uses the library gives it one.
package logging

import (
	"context"
	"log/slog"
)

// discard is a handler that is enabled for no level and so takes no record.
type discard struct{}

func (discard) Enabled(context.Context, slog.Level) bool  { return false }
func (discard) Handle(context.Context, slog.Record) error { return nil }
func (d discard) WithAttrs([]slog.Attr) slog.Handler      { return d }
func (d discard) WithGroup(string) slog.Handler           { return d }

var silent = slog.New(discard{})

// Discard returns a logger that writes nothing. A call to it costs the
// question whether its level is enabled and nothing else.
func Discard() *slog.Logger {
	return silent
}

// Or returns l, and the logger that writes nothing for nil.
func Or(l *slog.Logger) *slog.Logger {
	if l == nil {
		return silent
	}
	return l
}
