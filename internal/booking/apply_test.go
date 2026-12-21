package booking

import "testing"

func hold(req, customer, show string, seats []string, at int64) Command {
	return Command{RequestID: req, Type: CmdHold, ShowID: show, SeatIDs: seats, CustomerID: customer, LeaderTime: at}
}

func confirm(req, customer, show string, seats []string, at int64) Command {
	return Command{RequestID: req, Type: CmdConfirm, ShowID: show, SeatIDs: seats, CustomerID: customer, LeaderTime: at}
}

func release(req, customer, show string, seats []string, at int64) Command {
	return Command{RequestID: req, Type: CmdRelease, ShowID: show, SeatIDs: seats, CustomerID: customer, LeaderTime: at}
}

// one millisecond before the HoldTTLL
func TestHoldJustBeforeExpiryIsRefused(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	res := s.Apply(2, hold("r2", "bob", "S1", []string{"A1"}, HoldTTLL-1))
	if res.Code != SeatTaken {
		t.Fatalf("got %s, want SEAT_TAKEN (hold still active)", res.Code)
	}
}

// At the exact end of the hold (30,000)
func TestHoldAtExpiryIsAllowed(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	res := s.Apply(2, hold("r2", "bob", "S1", []string{"A1"}, HoldTTLL))
	if res.Code != OK {
		t.Fatalf("got %s, want OK (hold is over at HoldUntil)", res.Code)
	}
	if got := s.Seats["S1/A1"].HeldBy; got != "bob" {
		t.Fatalf("seat is held by %q, want bob", got)
	}
}

// already hold ticket.not allowed to hold to another customer
func TestHoldTakenSeat(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	res := s.Apply(2, hold("r2", "bob", "S1", []string{"A1"}, 5000))
	if res.Code != SeatTaken {
		t.Fatalf("got %s, want SEAT_TAKEN", res.Code)
	}
	if got := s.Seats["S1/A1"].HeldBy; got != "alice" {
		t.Fatalf("seat is held by %q, want alice", got)
	}
}

// a free seat can be hold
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

func TestHoldIsAllorNothing(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A2"}, 0))

	res := s.Apply(2, hold("r2", "bob", "S1", []string{"A1", "A2", "A3"}, 1000))

	if res.Code != SeatTaken {
		t.Fatalf("got %s, want SEAT_TAKEN", res.Code)
	}

}

func TestHoldUnknownShow(t *testing.T) {
	s := newTestState()
	res := s.Apply(1, hold("r1", "alice", "S9", []string{"Z99"}, 0))
	if res.Code != NoSuchShow {
		t.Fatalf("got %s, want NO_SUCH_SHOW", res.Code)
	}
}

func TestHoldUnknownSeat(t *testing.T) {
	s := newTestState()
	res := s.Apply(1, hold("r1", "alice", "S1", []string{"Z99"}, 0))
	if res.Code != NoSuchSeat {
		t.Fatalf("got %s, want NO_SUCH_SEAT", res.Code)
	}
}

func TestHoldEmptyRequestID(t *testing.T) {
	s := newTestState()
	res := s.Apply(1, hold("", "alice", "S1", []string{"A1"}, 0))
	if res.Code != BadRequest {
		t.Fatalf("got %s, want BAD_REQUEST", res.Code)
	}
}

func TestHoldZeroSeats(t *testing.T) {
	s := newTestState()
	res := s.Apply(1, hold(" ", "alice", "S1", []string{}, 0))
	if res.Code != TooManySeats {
		t.Fatalf("got %s, want Zero Seats", res.Code)
	}
}

func TestHoldTooManySeats(t *testing.T) {
	s := newTestState()
	seats := []string{"A1", "A2", "A3", "A4", "A5", "A6", "A7"}
	res := s.Apply(1, hold("r1", "alice", "S1", seats, 0))
	if res.Code != TooManySeats {
		t.Fatalf("got %s, want TOO MANY SEATS", res.Code)
	}
}

func TestRetryWhileHoldActive(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	res := s.Apply(2, hold("r1", "alice", "S1", []string{"A1"}, 5000))
	if res.Code != OK {
		t.Fatalf("got %s, want OK (same request retried)", res.Code)
	}
	if got := s.Seats["S1/A1"].HoldUntil; got != HoldTTLL {
		t.Fatalf("HoldUntil is %d, want %d (must not be extended)", got, HoldTTLL)
	}
}

func TestOldDuplicateDoesNotReholdSeat(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	s.Apply(2, hold("r1", "alice", "S1", []string{"A1"}, 70000))
	if got := effective(s.Seats["S1/A1"], 70000); got != Available {
		t.Fatalf("A1 is %s at 70000, want AVAILABLE (no ghost hold)", got)
	}
}

func TestConfirmSuccess(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1", "A2"}, 0))
	res := s.Apply(2, confirm("r2", "alice", "S1", []string{"A1", "A2"}, 5000))
	if res.Code != OK {
		t.Fatalf("got %s, want OK", res.Code)
	}
	if res.BookingID != "B2" {
		t.Fatalf("got booking ID %q, want B2", res.BookingID)
	}
	if got := s.Seats["S1/A1"].Status; got != Booked {
		t.Fatalf("A1 is %s, want BOOKED", got)
	}
	if got := s.Seats["S1/A2"].Status; got != Booked {
		t.Fatalf("A2 is %s, want BOOKED", got)
	}
	if _, ok := s.Bookings["B2"]; !ok {
		t.Fatalf("booking B2 was not stored")
	}
}

func TestConfirmAfterExpiry(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	res := s.Apply(2, confirm("r2", "alice", "S1", []string{"A1"}, HoldTTLL))
	if res.Code != HoldExpired {
		t.Fatalf("got %s, want HOLD_EXPIRED", res.Code)
	}
	if got := s.Seats["S1/A1"].Status; got == Booked {
		t.Fatalf("A1 must not be BOOKED after an expired confirm")
	}
}

func TestConfirmByWrongCustomer(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	res := s.Apply(2, confirm("r2", "bob", "S1", []string{"A1"}, 5000))
	if res.Code != NotHolder {
		t.Fatalf("got %s, want NOT_HOLDER", res.Code)
	}
}

func TestConfirmIsAllOrNothing(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	s.Apply(2, hold("r2", "bob", "S1", []string{"A2"}, 0))
	res := s.Apply(3, confirm("r3", "alice", "S1", []string{"A1", "A2"}, 5000))
	if res.Code != NotHolder {
		t.Fatalf("got %s, want NOT_HOLDER", res.Code)
	}
	if got := s.Seats["S1/A1"].Status; got != Held {
		t.Fatalf("A1 is %s, want HELD (nothing must change)", got)
	}
}

func TestReleaseFreesSeat(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	res := s.Apply(2, release("r2", "alice", "S1", []string{"A1"}, 5000))
	if res.Code != OK {
		t.Fatalf("got %s, want OK", res.Code)
	}
	// Bob can now hold A1 right away, at time 6000 (long before 30000)
	res = s.Apply(3, hold("r3", "bob", "S1", []string{"A1"}, 6000))
	if res.Code != OK {
		t.Fatalf("bob got %s, want OK", res.Code)
	}
}

func TestReleaseByWrongCustomer(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	res := s.Apply(2, release("r2", "bob", "S1", []string{"A1"}, 5000))
	if res.Code != NotHolder {
		t.Fatalf("got %s, want NOT_HOLDER", res.Code)
	}
}

func TestReleaseBookedSeatIsRefused(t *testing.T) {
	s := newTestState()
	s.Apply(1, hold("r1", "alice", "S1", []string{"A1"}, 0))
	s.Apply(2, confirm("r2", "alice", "S1", []string{"A1"}, 5000))
	res := s.Apply(3, release("r3", "alice", "S1", []string{"A1"}, 6000))
	if res.Code != HoldExpired {
		t.Fatalf("got %s, want HOLD_EXPIRED", res.Code)
	}
	if got := s.Seats["S1/A1"].Status; got != Booked {
		t.Fatalf("A1 is %s, want BOOKED (a sold seat must stay sold)", got)
	}
}
