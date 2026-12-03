package main

import (
	"flag"
	"os"
	"github.com/InteleyenLab/ContentCalendarLite/calendar"
)

func main() {
	brand := flag.String("brand", "My brand", "Brand or product name")
	channel := flag.String("channel", "LinkedIn", "Main channel")
	objective := flag.String("objective", "educate", "Content objective")
	flag.Parse()
	_ = calendar.WriteCSV(os.Stdout, calendar.Build(*brand, *channel, *objective))
}