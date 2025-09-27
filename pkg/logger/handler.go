package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"time"
)

type handler struct {
	writer io.Writer
	level  slog.Level
	attrs  []slog.Attr
	groups []string
}

func NewHandler(writer io.Writer, level slog.Level) slog.Handler {
	return &handler{
		writer: writer,
		level:  level,
	}
}

func (h *handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *handler) Handle(_ context.Context, record slog.Record) error {
	timestamp := record.Time.Format(time.RFC3339)
	levelStr := record.Level.String()
	message := record.Message

	output := fmt.Sprintf("%s [%s] %s", timestamp, levelStr, message)

	attrs := make(map[string]interface{})

	for _, attr := range h.attrs {
		key := attr.Key
		if len(h.groups) > 0 {
			for _, group := range h.groups {
				key = group + "." + key
			}
		}
		attrs[key] = attr.Value.Any()
	}

	if record.NumAttrs() > 0 {
		record.Attrs(func(attr slog.Attr) bool {
			attrs[attr.Key] = attr.Value.Any()
			return true
		})
	}

	if len(attrs) > 0 {
		jsonData, err := json.MarshalIndent(attrs, "", "    ")
		if err != nil {
			return err
		}
		output += " " + string(jsonData)
	}

	output += "\n"
	_, err := h.writer.Write([]byte(output))
	return err
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, 0, len(h.attrs)+len(attrs))
	newAttrs = append(newAttrs, h.attrs...)
	newAttrs = append(newAttrs, attrs...)

	return &handler{
		writer: h.writer,
		level:  h.level,
		attrs:  newAttrs,
		groups: h.groups,
	}
}

func (h *handler) WithGroup(name string) slog.Handler {
	newGroups := make([]string, 0, len(h.groups)+1)
	newGroups = append(newGroups, h.groups...)
	newGroups = append(newGroups, name)

	return &handler{
		writer: h.writer,
		level:  h.level,
		attrs:  h.attrs,
		groups: newGroups,
	}
}
