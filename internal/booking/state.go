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
		}

	}

	return s
}
