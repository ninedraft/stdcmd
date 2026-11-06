package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"uuid"

	"github.com/ninedraft/stdcmd/internal/run"
)

func main() {
	run.Main(func() (int, error) {
		version := flag.String("v", "4", "UUID version to generate: 4, 7, or 0 (nil)")
		run.SetUsage(`Usage: uuid [-v version] [UUID]
Generate a UUID (version 4 by default), or validate and print one UUID. -v is only for generation.`)
		flag.Parse()
		args := flag.Args()
		versionSet := false
		flag.Visit(func(f *flag.Flag) {
			versionSet = versionSet || f.Name == "v"
		})
		if len(args) > 1 {
			return 1, errors.New("accepts at most one UUID to validate")
		}

		var result uuid.UUID
		if len(args) == 1 {
			if versionSet {
				return 1, errors.New("-v cannot be used when validating a UUID")
			}
			parsed, err := uuid.Parse(args[0])
			if err != nil {
				return 1, fmt.Errorf("parsing UUID: %w", err)
			}
			result = parsed
		} else {
			switch *version {
			case "0":
				result = uuid.Nil()
			case "4":
				result = uuid.NewV4()
			case "7":
				result = uuid.NewV7()
			default:
				return 1, fmt.Errorf("unsupported UUID version %q", *version)
			}
		}

		if _, err := fmt.Fprintln(os.Stdout, result); err != nil {
			return 1, fmt.Errorf("writing output: %w", err)
		}
		return 0, nil
	})
}
