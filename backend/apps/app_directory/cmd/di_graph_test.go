package main

import (
	"testing"

	"go.uber.org/fx"
)

func TestDIGraphResolves(t *testing.T) {
	if err := fx.ValidateApp(CommonModules); err != nil {
		t.Fatal(err)
	}
}
