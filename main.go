package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"filippo.io/age"
	"filippo.io/age/plugin"
)

const pluginName = "1p-pq"

func parseIdentityFromOp(opReference string) (*age.HybridIdentity, error) {
	d, err := exec.Command("op", "read", opReference).Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("%s: %s", ee.Error(), string(ee.Stderr))
		}
		return nil, err
	}

	return age.ParseHybridIdentity(strings.TrimSpace(string(d)))
}

type Identity struct {
	data []byte
}

func (i *Identity) Unwrap(s []*age.Stanza) ([]byte, error) {
	pq, err := parseIdentityFromOp(string(i.data))
	if err != nil {
		return nil, err
	}

	return pq.Unwrap(s)
}

func main() {
	p, err := plugin.New(pluginName)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	p.HandleIdentity(func(data []byte) (age.Identity, error) {
		return &Identity{data: data}, nil
	})

	p.RegisterFlags(nil)

	var generateRef string
	flag.StringVar(&generateRef, "generate", "", "1Password secret reference to generate identity from")
	flag.Parse()

	if generateRef != "" {
		_, err := parseIdentityFromOp(generateRef)
		if err != nil {
			fmt.Println("failed to load identity from 1Password:", err)
			os.Exit(1)
		}
		fmt.Println(plugin.EncodeIdentity(pluginName, []byte(generateRef)))
		return
	}

	os.Exit(p.Main())
}
