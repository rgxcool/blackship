package main

import (
	"testing"

	"go.uber.org/fx"
)

func TestDIGraphResolves(t *testing.T) {
	if err := fx.ValidateApp(AppModule); err != nil {
		t.Fatal(err)
	}
}
