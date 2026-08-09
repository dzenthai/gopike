package registry

import "encoding/json"

type Registry struct {
	Aliases map[string]string
}

func New() (*Registry, error) {
	aliases := make(map[string]string)

	if err := json.Unmarshal(File, &aliases); err != nil {
		return nil, err
	}

	return &Registry{
		Aliases: aliases,
	}, nil
}
