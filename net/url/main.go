package main

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"

	"github.com/ninedraft/stdcmd/internal/run"
)

func main() {
	run.Main(func() (int, error) {
		run.SetUsage("url <command> [arguments]", "Escape or unescape a URL string, or extract a URL field.\nCommands:\n  query-escape <string>     Escape a query component.\n  query-unescape <string>   Unescape a query component.\n  path-escape <string>      Escape a path component.\n  path-unescape <string>    Unescape a path component.\n  get <field> <url>         Extract scheme, host, hostname, port, path, raw-query, or fragment.")
		flag.Parse()
		args := flag.Args()
		if len(args) == 0 {
			return 1, errors.New("missing command")
		}

		var result string
		var err error
		switch args[0] {
		case "query-escape", "query-unescape", "path-escape", "path-unescape":
			if len(args) != 2 {
				return 1, fmt.Errorf("%s requires one string", args[0])
			}
			switch args[0] {
			case "query-escape":
				result = url.QueryEscape(args[1])
			case "query-unescape":
				result, err = url.QueryUnescape(args[1])
			case "path-escape":
				result = url.PathEscape(args[1])
			case "path-unescape":
				result, err = url.PathUnescape(args[1])
			}
		case "get":
			if len(args) != 3 {
				return 1, errors.New("get requires a field and URL")
			}
			parsed, parseErr := url.Parse(args[2])
			if parseErr != nil {
				return 1, fmt.Errorf("parsing URL: %w", parseErr)
			}
			switch args[1] {
			case "scheme":
				result = parsed.Scheme
			case "host":
				result = parsed.Host
			case "hostname":
				result = parsed.Hostname()
			case "port":
				result = parsed.Port()
			case "path":
				result = parsed.Path
			case "raw-query":
				result = parsed.RawQuery
			case "fragment":
				result = parsed.Fragment
			default:
				return 1, fmt.Errorf("unknown URL field %q", args[1])
			}
		default:
			return 1, fmt.Errorf("unknown command %q", args[0])
		}
		if err != nil {
			return 1, fmt.Errorf("%s: %w", args[0], err)
		}
		if _, err := fmt.Fprint(os.Stdout, result); err != nil {
			return 1, fmt.Errorf("writing output: %w", err)
		}
		return 0, nil
	})
}
