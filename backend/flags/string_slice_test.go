package flags

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/heetch/confita"
	"github.com/heetch/confita/backend"
)

type jsonDefaults string

func (jsonDefaults) Name() string { return "json" }

func (jsonDefaults) Get(context.Context, string) ([]byte, error) {
	return nil, backend.ErrNotFound
}

func (d jsonDefaults) Unmarshal(_ context.Context, to any) error {
	return json.Unmarshal([]byte(d), to)
}

func TestStringSliceHelp(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"test", "-endpoints=one,two"}

	cfg := struct {
		Endpoints []string `config:"endpoints"`
		Empty     []string `config:"empty"`
		Names     []string `config:"names,description=server names"`
		Ports     []string "config:\"ports,description=TCP `ports`\""
	}{Endpoints: []string{"localhost:2379", "localhost:2380"}}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	var help bytes.Buffer
	fs.SetOutput(&help)
	// A previous backend can reuse the backing array of a nonempty slice.
	file := jsonDefaults(`{"endpoints":["from-file"]}`)
	if err := confita.NewLoader(file, &Backend{fs}).Load(context.Background(), &cfg); err != nil {
		t.Fatal(err)
	}
	fs.PrintDefaults()
	for _, want := range []string{
		"-endpoints strings",
		"(default localhost:2379,localhost:2380)",
		"server names, comma-separated strings",
		"-ports ports",
	} {
		if !strings.Contains(help.String(), want) {
			t.Errorf("missing %q in help:\n%s", want, help.String())
		}
	}
	if got := fs.Lookup("empty").DefValue; got != "" {
		t.Errorf("empty slice default = %q, want empty string", got)
	}
	if got := fs.Lookup("ports").Usage; got != "TCP `ports`" {
		t.Errorf("explicit usage changed to %q", got)
	}
	if !slices.Equal(cfg.Endpoints, []string{"one", "two"}) {
		t.Errorf("parsed endpoints = %v", cfg.Endpoints)
	}
}
