package shared

import (
	"flag"
	"fmt"
	"os"
	"regexp"
)

var placeIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func ValidPlaceID(placeID string) bool {
	return placeIDPattern.MatchString(placeID)
}

func ParsePlaceIDFlag() string {
	return ParsePlaceIDArgs(os.Args[0], os.Args[1:])
}

// ParsePlaceIDArgs parses the required -place-id flag from args, e.g. the
// arguments after a subcommand. name is used in the usage message. It exits
// with usage information if the flag is missing or invalid.
func ParsePlaceIDArgs(name string, args []string) string {
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	placeID := fs.String("place-id", "", "Colruyt store (place) ID to work on, e.g. 605 (required)")
	_ = fs.Parse(args) // ExitOnError: exits on a parse error
	if !placeIDPattern.MatchString(*placeID) {
		fmt.Fprintf(os.Stderr, "invalid or missing -place-id %q\n\n", *placeID)
		fs.Usage()
		os.Exit(2)
	}
	return *placeID
}
