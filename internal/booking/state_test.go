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

func TestNewStateInitializesAvailableSeats(t *testing.T) {
	s := newTestState()
	if got := len(s.Seats); got != 200 {
		t.Fatalf("got %d seats, want 200", got)
	}

	for _, showID := range []string{"S1", "S2", "S3", "S4"} {
		for row := 'A'; row <= 'J'; row++ {
			for col := '1'; col <= '5'; col++ {
				seatID := string([]rune{row, col})
				key := showID + "/" + seatID
				want := Seat{ShowID: showID, SeatID: seatID, Status: Available}
				if seat := s.Seats[key]; seat == nil || *seat != want {
					t.Errorf("seat %s = %+v, want %+v", key, seat, want)
				}
			}
		}
	}
}
