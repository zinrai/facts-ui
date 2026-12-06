package main

import "testing"

func TestInventoryIsAtTheURLItsPathsAreAddedTo(t *testing.T) {
	for given, want := range map[string]string{"http://127.0.0.1:8080": "http://127.0.0.1:8080", "https://inventory.example/facts/": "https://inventory.example/facts"} {
		if inv, err := newInventory(given); err != nil || inv.base != want {
			t.Errorf("inventory at %s = %q, %v, want %q", given, inv.base, err, want)
		}
	}
}

func TestURLThatPathsCannotBeAddedToIsRefused(t *testing.T) {
	for _, given := range []string{"127.0.0.1:8080", "http://", "ftp://inventory.example", "http://inventory.example/?x", "http://inventory.example/#x"} {
		if _, err := newInventory(given); err == nil {
			t.Errorf("inventory at %q is taken, want it refused", given)
		}
	}
}
