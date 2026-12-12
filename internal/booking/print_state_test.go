package booking

import (
	"fmt"
	"testing"
)

func TestPrintState(t *testing.T) {
	s := NewState([]string{"T1", "T2"}, []string{"M1", "M2"}, 10, 5)

	fmt.Println("shows:", len(s.Shows), "seats:", len(s.Seats))

	for _, id := range s.ShowOrder {
		show := s.Shows[id]
		fmt.Printf("%s -> theater %s, movie %s\n", show.ID, show.TheaterID, show.MovieID)
	}

	if err := s.PrintShow("S3"); err != nil {
		t.Fatal(err)
	}

	if seat, ok := s.Seats["S2/A5"]; ok {
		fmt.Printf("%+v\n", *seat)
	} else {
		fmt.Println("S1/A1 not found")
	}
}
