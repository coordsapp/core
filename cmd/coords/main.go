package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/coordsapp/core/internal/coords"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return errors.New("missing command")
	}

	switch args[0] {
	case "encode":
		if len(args) != 4 {
			printUsage()
			return errors.New("encode expects 3 arguments: <lat> <lng> <alt>")
		}
		lat, err := strconv.ParseFloat(args[1], 64)
		if err != nil {
			return fmt.Errorf("invalid latitude: %w", err)
		}
		lng, err := strconv.ParseFloat(args[2], 64)
		if err != nil {
			return fmt.Errorf("invalid longitude: %w", err)
		}
		alt, err := strconv.ParseFloat(args[3], 64)
		if err != nil {
			return fmt.Errorf("invalid altitude: %w", err)
		}
		uri, err := coords.Encode(lat, lng, alt)
		if err != nil {
			return err
		}
		fmt.Println(uri)
		return nil
	case "decode":
		if len(args) != 2 {
			printUsage()
			return errors.New("decode expects 1 argument: <uri>")
		}
		lat, lng, alt, err := coords.Decode(args[1])
		if err != nil {
			return err
		}
		fmt.Printf("lat=%.6f\n", lat)
		fmt.Printf("lng=%.6f\n", lng)
		fmt.Printf("alt=%.2f\n", alt)
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  coords encode <lat> <lng> <alt>")
	fmt.Fprintln(os.Stderr, "  coords decode <uri>")
}
