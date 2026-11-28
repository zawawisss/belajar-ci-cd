package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type student struct {
	ID    string
	Name  string
	Grade int
}

var data = []student{
	student{"E001", "Zawawi", 2},
	student{"E002", "Selvi", 1},
	student{"E003", "Budi", 3},
}

func users(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "GET" {
		result, err := json.Marshal(data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Write(result)
		return
	}

	if r.Method == "POST" {
		id := r.FormValue("id")

		for _, each := range data {
			if each.ID == id {
				result, err := json.Marshal(each)

				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				w.Write(result)
				return
			}
		}
		http.Error(w, "", http.StatusBadRequest)
	}
}

func main() {
	http.HandleFunc("/users", users)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
