package booking

import (
	"fmt"
)

// effective returns the real status of a seat at time "now".
// Only an expired hold turns into Available. Every other status stays as it is.
func effective(seat *Seat, now int64) SeatStatus {
	if seat.Status == Held && now >= seat.HoldUntil {
		return Available
	}
	return seat.Status
}

// Apply is the only way to change the state.
// It handles the lock and idempotency, then calls applyHold.
func (s *State) Apply(index uint64, cmd Command) Result {
	s.mu.Lock()
	defer s.mu.Unlock()

	if cmd.RequestID == "" {
		return Result{Code: BadRequest}
	}
	if old, seen := s.Applied[cmd.RequestID]; seen {
		return old
	}

	var res Result
	switch cmd.Type {
	case CmdHold:
		res = s.applyHold(cmd)
	case CmdConfirm:
		res = s.applyConfirm(index, cmd)
	case CmdRelease:
		res = s.applyRelease(cmd)
	default:
		res = Result{Code: BadRequest}
	}
	s.Applied[cmd.RequestID] = res
	return res
}

// applyHold does the real work. The caller already holds the lock.
func (s *State) applyHold(cmd Command) Result {
	if len(cmd.SeatIDs) == 0 || len(cmd.SeatIDs) > maxSeatsPerHold {
		return Result{Code: TooManySeats}
	}
	if _, ok := s.Shows[cmd.ShowID]; !ok {
		return Result{Code: NoSuchShow}
	}

	// Loop 1: only check, change nothing
	for _, id := range cmd.SeatIDs {
		seat, ok := s.Seats[seatKey(cmd.ShowID, id)]
		if !ok {
			return Result{Code: NoSuchSeat}
		}
		if effective(seat, cmd.LeaderTime) != Available {
			return Result{Code: SeatTaken}
		}
	}

	// Loop 2: now it is safe to change
	for _, id := range cmd.SeatIDs {
		seat := s.Seats[seatKey(cmd.ShowID, id)]
		seat.Status = Held
		seat.HeldBy = cmd.CustomerID
		seat.HoldUntil = cmd.LeaderTime + HoldTTLL
	}

	return Result{Code: OK}
}

func (s *State) applyConfirm(index uint64, cmd Command) Result {

	for _, id := range cmd.SeatIDs {
		seat, ok := s.Seats[seatKey(cmd.ShowID, id)]
		if !ok {
			return Result{Code: NoSuchSeat}
		}
		if effective(seat, cmd.LeaderTime) != Held {
			return Result{Code: HoldExpired}
		}
		if seat.HeldBy != cmd.CustomerID {
			return Result{Code: NotHolder}
		}
	}

	bookingId := fmt.Sprintf("B%d", index)
	for _, id := range cmd.SeatIDs {
		seat := s.Seats[seatKey(cmd.ShowID, id)]
		seat.Status = Booked
		seat.BookingID = bookingId

	}

	s.Bookings[bookingId] = &Booking{
		ID:         bookingId,
		ShowID:     cmd.ShowID,
		SeatIDs:    cmd.SeatIDs,
		CustomerID: cmd.CustomerID,
		LogIndex:   index,
	}

	return Result{Code: OK, BookingID: bookingId}
}

func (s *State) applyRelease(cmd Command) Result {
	if len(cmd.SeatIDs) == 0 || len(cmd.SeatIDs) > maxSeatsPerHold {
		return Result{Code: TooManySeats}
	}
	if _, ok := s.Shows[cmd.ShowID]; !ok {
		return Result{Code: NoSuchShow}
	}

	// Validate every seat before changing any of them.
	for _, id := range cmd.SeatIDs {
		seat, ok := s.Seats[seatKey(cmd.ShowID, id)]
		if !ok {
			return Result{Code: NoSuchSeat}
		}
		if effective(seat, cmd.LeaderTime) != Held {
			return Result{Code: HoldExpired}
		}
		if seat.HeldBy != cmd.CustomerID {
			return Result{Code: NotHolder}
		}
	}

	for _, id := range cmd.SeatIDs {
		seat := s.Seats[seatKey(cmd.ShowID, id)]
		seat.Status = Available
		seat.HeldBy = ""
		seat.HoldUntil = 0
		seat.BookingID = ""
	}

	return Result{Code: OK}
}
