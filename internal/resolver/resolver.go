package resolver

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type Resolver struct {
	aliases map[string]string
}

func New(aliases map[string]string) *Resolver {
	return &Resolver{
		aliases: aliases,
	}
}

func (r *Resolver) Resolve(alias string) (string, bool) {
	module, ok := r.aliases[alias]
	return module, ok
}

func (r *Resolver) ResolveVersion(alias string, version string) (string, error) {
	module, ok := r.aliases[alias]
	if !ok {
		return "", fmt.Errorf("unknown alias: %s", alias)
	}

	major := majorVersion(version)

	if major <= 1 {
		return module + "@" + version, nil
	}

	versionedModule := fmt.Sprintf(
		"%s/v%d",
		module,
		major,
	)

	if moduleVersionExists(versionedModule, version) {
		return versionedModule + "@" + version, nil
	}

	if moduleVersionExists(module, version) {
		return module + "@" + version, nil
	}

	return "", fmt.Errorf(
		"module %s@%s not found",
		module,
		version,
	)
}

func majorVersion(version string) int {
	version = strings.TrimPrefix(version, "v")

	parts := strings.SplitN(version, ".", 2)

	if len(parts) == 0 {
		return 0
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0
	}

	return major
}

func moduleVersionExists(module string, version string) bool {
	moduleVersion := module + "@" + version

	cmd := exec.Command(
		"go",
		"list",
		"-m",
		moduleVersion,
	)

	err := cmd.Run()

	return err == nil
}
