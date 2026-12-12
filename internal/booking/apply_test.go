package booking

import "testing"

func hold(req, customer, show string, seats []string, at int64) Command {
	return Command{RequestID: req, Type: CmdHold, ShowID: show, SeatIDs: seats, CustomerID: customer, LeaderTime: at}
}

func TestHoldAvailableSeat(t *testing.T) {
	s := newTestState()
	res := s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 1000))
	if res.Code != OK {
		t.Fatalf("got %s, want OK", res.Code)
	}
	seat := s.Seats["S1/A1"]
	if seat.Status != Held || seat.HeldBy != "alice" || seat.HoldUntil != 1000+HoldTTLL {
		t.Fatalf("unexpected seat: %+v", *seat)
	}
}
