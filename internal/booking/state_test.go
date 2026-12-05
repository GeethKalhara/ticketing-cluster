package booking

import "testing"

func newTestState() *State {
	return NewState([]string{"T1", "T2"}, []string{"M1", "M2"}, 10, 5)
}

func TestNewStateHasFourShows(t *testing.T) {
	s := newTestState()
	t.Logf("show count: %d", len(s.Shows))
	if len(s.Shows) != 4 {
		t.Fatalf("got %d shows, want 4", len(s.Shows))
	}
}
