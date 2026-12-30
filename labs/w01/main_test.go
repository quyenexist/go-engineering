package main

import "testing"

func TestSharedStorage(t *testing.T) {
	first := wallet{entries: []int64{100}}
	second := first
	second.entries[0] = 70
	if first.entries[0] != 70 {
		t.Fatal("expected shared backing storage")
	}
	second.entries = []int64{10}
	if first.entries[0] != 70 {
		t.Fatal("replacement changed the original slice")
	}
}
