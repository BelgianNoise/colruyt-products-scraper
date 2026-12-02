package shared

import (
	"flag"
	"fmt"
	"os"
	"regexp"
)

// The place ID ends up in storage keys, so only allow characters that are
// safe in a path segment.
var placeIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func ParsePlaceIDFlag() string {
	placeID := flag.String("place-id", "", "Colruyt store (place) ID to work on, e.g. 605 (required)")
	flag.Parse()
	if !placeIDPattern.MatchString(*placeID) {
		fmt.Fprintf(os.Stderr, "invalid or missing -place-id %q\n\n", *placeID)
		flag.Usage()
		os.Exit(2)
	}
	return *placeID
}
