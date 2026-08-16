package prefs

import "testing"

func TestSetColdStart(t *testing.T) {
	s := New()
	s.Set("ui", "theme", "dark")
	v, ok := s.Get("ui", "theme")
	if !ok || v != "dark" {
		t.Fatalf("got %q ok=%v", v, ok)
	}
}
