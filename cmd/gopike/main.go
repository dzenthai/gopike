package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/dzenthai/gopike/internal/registry"
	"github.com/dzenthai/gopike/internal/resolver"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Println("usage: gopike <alias>[:version]")
		os.Exit(1)
	}

	reg, err := registry.New()
	if err != nil {
		fmt.Println("failed to load registry:", err)
		os.Exit(1)
	}

	res := resolver.New(reg.Aliases)

	input := args[0]

	var module string

	switch {
	case strings.Contains(input, ":"):
		parts := strings.SplitN(input, ":", 2)

		alias := parts[0]
		version := parts[1]

		resolved, err := res.ResolveVersion(alias, version)
		if err != nil {
			fmt.Println("error:", err)
			os.Exit(1)
		}

		module = resolved
	default:
		resolved, ok := res.Resolve(input)

		if !ok {
			fmt.Printf("unknown alias: %s\n", input)
			os.Exit(1)
		}

		module = resolved
	}

	cmd := exec.Command("go", "get", module)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err = cmd.Run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
