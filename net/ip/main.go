package main

import (
	"errors"
	"flag"
	"fmt"
	"net/netip"
	"os"
	"strconv"

	"github.com/ninedraft/stdcmd/internal/run"
)

func main() {
	run.Main(func() (int, error) {
		run.SetUsage("ip <command> [arguments]", "Parse and manipulate IP addresses and prefixes.\nCommands:\n  normalize <address>             Print the canonical address.\n  mask <prefix>                   Clear host bits in a prefix.\n  contains <prefix> <address>     Test whether a prefix contains an address.\n  overlaps <prefix1> <prefix2>    Test whether prefixes overlap.\n  next <address>                  Print the next address.\n  prev <address>                  Print the previous address.\n  unmap <address>                 Convert a mapped IPv4 address to IPv4.\n  prefix <address> <bits>         Attach a prefix length to an address.")
		flag.Parse()
		args := flag.Args()
		if len(args) == 0 {
			return 1, errors.New("missing command")
		}

		var result string
		switch args[0] {
		case "normalize", "next", "prev", "unmap":
			if len(args) != 2 {
				return 1, fmt.Errorf("%s requires one address", args[0])
			}
			addr, err := netip.ParseAddr(args[1])
			if err != nil {
				return 1, fmt.Errorf("parsing address: %w", err)
			}
			switch args[0] {
			case "normalize":
				result = addr.String()
			case "next":
				addr = addr.Next()
			case "prev":
				addr = addr.Prev()
			case "unmap":
				addr = addr.Unmap()
			}
			if !addr.IsValid() {
				return 1, fmt.Errorf("%s address is out of range", args[0])
			}
			if args[0] != "normalize" {
				result = addr.String()
			}
		case "mask":
			if len(args) != 2 {
				return 1, errors.New("mask requires one prefix")
			}
			prefix, err := netip.ParsePrefix(args[1])
			if err != nil {
				return 1, fmt.Errorf("parsing prefix: %w", err)
			}
			result = prefix.Masked().String()
		case "contains", "overlaps":
			if len(args) != 3 {
				return 1, fmt.Errorf("%s requires two prefixes/addresses", args[0])
			}
			prefix, err := netip.ParsePrefix(args[1])
			if err != nil {
				return 1, fmt.Errorf("parsing prefix: %w", err)
			}
			if args[0] == "contains" {
				addr, err := netip.ParseAddr(args[2])
				if err != nil {
					return 1, fmt.Errorf("parsing address: %w", err)
				}
				result = strconv.FormatBool(prefix.Contains(addr))
			} else {
				other, err := netip.ParsePrefix(args[2])
				if err != nil {
					return 1, fmt.Errorf("parsing prefix: %w", err)
				}
				result = strconv.FormatBool(prefix.Overlaps(other))
			}
		case "prefix":
			if len(args) != 3 {
				return 1, errors.New("prefix requires an address and bit count")
			}
			addr, err := netip.ParseAddr(args[1])
			if err != nil {
				return 1, fmt.Errorf("parsing address: %w", err)
			}
			bits, err := strconv.Atoi(args[2])
			if err != nil {
				return 1, fmt.Errorf("parsing prefix length: %w", err)
			}
			if bits < 0 || bits > addr.BitLen() {
				return 1, fmt.Errorf("prefix length %d out of range for %s", bits, addr)
			}
			result = netip.PrefixFrom(addr, bits).String()
		default:
			return 1, fmt.Errorf("unknown command %q", args[0])
		}
		if _, err := fmt.Fprintln(os.Stdout, result); err != nil {
			return 1, fmt.Errorf("writing output: %w", err)
		}
		return 0, nil
	})
}
