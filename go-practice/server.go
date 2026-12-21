package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Hello struct {
	Name string `json:"name"`
}

func main() {

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {

		var h Hello

		err := json.NewDecoder(r.Body).Decode(&h)
		if err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(w, "Hello %s\n", h.Name)

	})

	fmt.Println("server starting on port 9001")
	err2 := http.ListenAndServe(":9001", nil)
	fmt.Println("server stopped:", err2)

}
