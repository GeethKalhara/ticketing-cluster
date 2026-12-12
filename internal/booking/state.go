package booking

import (
	"fmt"
	"sync"
)

type State struct {
	mu        sync.RWMutex
	ShowOrder []string
	Shows     map[string]*Show
	Seats     map[string]*Seat
	Bookings  map[string]*Booking
	Applied   map[string]Result
}

// initializing a newState
func NewState(theaters, movies []string, rows, cols int) *State {
	s := &State{
		Shows:    make(map[string]*Show),
		Seats:    make(map[string]*Seat),
		Bookings: make(map[string]*Booking),
		Applied:  make(map[string]Result),
	}

	n := 0
	//show ids
	for _, theater := range theaters {
		for _, movie := range movies {
			n++
			id := fmt.Sprintf("S%d", n)

			s.Shows[id] = &Show{
				ID:        id,
				TheaterID: theater,
				MovieID:   movie,
				Rows:      rows,
				Cols:      cols}

			s.ShowOrder = append(s.ShowOrder, id)

			for row := 0; row < rows; row++ {
				for col := 0; col < cols; col++ {
					seatID := SeatName(row, col)
					s.Seats[seatKey(id, seatID)] = &Seat{
						ShowID: id,
						SeatID: seatID,
						Status: Available,
					}
				}
			}
		}

	}

	return s
}

// PrintShow prints the movie, theater, and total seat capacity for a show.
func (s *State) PrintShow(showID string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	show, ok := s.Shows[showID]
	if !ok {
		return fmt.Errorf("show %q not found", showID)
	}

	_, err := fmt.Printf("%s -> movie %s, theater %s, total seats %d\n",
		show.ID, show.MovieID, show.TheaterID, show.Rows*show.Cols)
	return err
}
