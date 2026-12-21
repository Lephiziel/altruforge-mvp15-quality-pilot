package main

import "testing"

func TestGreeting(t *testing.T) {
	if got, want := greeting(), "hello from Findrail Harness E2E"; got != want {
		t.Fatalf("greeting() = %q, want %q", got, want)
	}
}
