package booking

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

	res := s.applyHold(cmd)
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
