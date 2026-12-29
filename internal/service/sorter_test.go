package service

import (
	"strings"
	"testing"

	"github.com/dexter2389/go-tailwind-sorter/internal/config"
)

func TestClassAttributeNames(t *testing.T) {
	cfg, err := config.New("")
	if err != nil {
		t.Fatal(err)
	}
	cfg.ClassAttributes = []string{"class", "x-bind:class"}
	sorter, err := SorterServiceNew(cfg, true, 1)
	if err != nil {
		t.Fatal(err)
	}

	const dynamic = `:class="openUp ? 'mb-1 bottom-full':'mt-1 top-full'"`
	for _, tt := range []struct {
		input, want string
		count       int
	}{
		{`<div ` + dynamic + ` class="flex block">`, `<div ` + dynamic + ` class="block flex">`, 1},
		{`data-class="flex block" subclass="flex block"`, `data-class="flex block" subclass="flex block"`, 0},
		{`class='flex block'`, `class='block flex'`, 1},
		{"<div\n\tx-bind:class = 'flex block'>", "<div\n\tx-bind:class = 'block flex'>", 1},
	} {
		violations, got := sorter.analyzeAndFixContent([]byte(tt.input))
		if string(got) != tt.want || len(violations) != tt.count {
			t.Errorf("%q: got %q (%d violations), want %q (%d violations)", tt.input, got, len(violations), tt.want, tt.count)
		}
		if tt.count == 1 && len(violations) == 1 && violations[0].StartOffset != strings.Index(tt.input, "flex block") {
			t.Errorf("%q: violation points at the wrong attribute", tt.input)
		}
	}
}
