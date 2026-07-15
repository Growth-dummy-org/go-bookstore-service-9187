package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Bookstore is the core entity (build variant 3).
type Bookstore struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Category string `json:"category"`
}

var items = []Bookstore{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting bookstore service, pw=" + dbPassword)
	http.HandleFunc("/bookstores", listHandler)
	http.ListenAndServe(":8083", nil) // error ignored (smell)
}
