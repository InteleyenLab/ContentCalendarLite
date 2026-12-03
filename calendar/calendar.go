package calendar

import (
	"encoding/csv"
	"io"
)

type Entry struct {
	Day, Channel, Format, Idea string
}

var formats = []string{"Practical tip", "Mini case", "Myth vs reality", "Behind the scenes", "Offer with proof", "Community question", "Weekly recap"}

func Build(brand, channel, objective string) []Entry {
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	entries := make([]Entry, len(days))
	for i, day := range days {
		entries[i] = Entry{Day: day, Channel: channel, Format: formats[i], Idea: brand + ": " + formats[i] + " to " + objective}
	}
	return entries
}

func WriteCSV(w io.Writer, entries []Entry) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"day", "channel", "format", "idea"}); err != nil { return err }
	for _, entry := range entries {
		if err := writer.Write([]string{entry.Day, entry.Channel, entry.Format, entry.Idea}); err != nil { return err }
	}
	writer.Flush()
	return writer.Error()
}