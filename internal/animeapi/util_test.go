package animeapi

import "testing"

func TestAppendUnique(t *testing.T) {
	domains := []string{"one.example", "two.example"}
	if got := appendUnique(domains, "one.example"); len(got) != 2 {
		t.Fatalf("duplicate changed length to %d", len(got))
	}
	if got := appendUnique(domains, "three.example"); len(got) != 3 || got[2] != "three.example" {
		t.Fatalf("unexpected append result: %#v", got)
	}
}
