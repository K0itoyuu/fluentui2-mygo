//go:build !js

package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/K0itoyuu/fluentui2-mygo/icons"
)

type iconStore struct{}

func (*iconStore) get(_ *ui.Context, style string, _ int, name string) (*ui.SVG, bool) {
	if style == "Filled" {
		return icons.Filled.Lookup(name), false
	}
	return icons.Regular.Lookup(name), false
}

func (*iconStore) retry() {}
