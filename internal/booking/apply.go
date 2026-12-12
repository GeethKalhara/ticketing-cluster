package booking

func effective(seat *Seat, now int64) SeatStatus {
	if seat.Status == Held && now < seat.HoldUntil {
		return Held
	}
	return Available
}

func (s *State) Apply(index int64, cmd Command) Result {

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, id := range cmd.SeatIDs {
		seat := s.Seats[seatKey(cmd.ShowID, id)]
		if effective(seat, cmd.LeaderTime) != Available { //Available
			return Result{Code: SeatTaken}
		}
	}

	for _, id := range cmd.SeatIDs {
		seat := s.Seats[seatKey(cmd.ShowID, id)]
		seat.Status = Held
		seat.HeldBy = cmd.CustomerID
		seat.HoldUntil = cmd.LeaderTime + HoldTTLL
	}

	return Result{Code: OK}
}
