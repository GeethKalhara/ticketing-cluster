package api

import (
	"sync"
	"time"

	"ticketing/internal/booking"
)

type Server struct {
	state     *booking.State
	mu        sync.Mutex
	nextIndex uint64
}

func NewServer(state *booking.State) *Server {
	return &Server{state: state}
}

// Submit is the one door for every write.
func (s *Server) Submit(cmd booking.Command) booking.Result {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextIndex++
	cmd.LeaderTime = time.Now().UnixMilli()
	return s.state.Apply(s.nextIndex, cmd)
}
