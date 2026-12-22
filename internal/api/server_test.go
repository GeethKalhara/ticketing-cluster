package api

import (
	"testing"

	"ticketing/internal/booking"
)

func TestSubmitHoldThenConfirm(t *testing.T) {
	state := booking.NewState([]string{"T1", "T2"}, []string{"M1", "M2"}, 10, 5)
	srv := NewServer(state)

	res := srv.Submit(booking.Command{RequestID: "r1", Type: booking.CmdHold, ShowID: "S1", SeatIDs: []string{"A1"}, CustomerID: "alice"})
	if res.Code != booking.OK {
		t.Fatalf("hold: got %s, want OK", res.Code)
	}

	res = srv.Submit(booking.Command{RequestID: "r2", Type: booking.CmdConfirm, ShowID: "S1", SeatIDs: []string{"A1"}, CustomerID: "alice"})
	if res.Code != booking.OK {
		t.Fatalf("confirm: got %s, want OK", res.Code)
	}
	if res.BookingID != "B2" {
		t.Fatalf("got booking ID %q, want B2", res.BookingID)
	}
}
