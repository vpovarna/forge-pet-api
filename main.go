package main

import (
	"log"
	"net/http"
)

func main() {
	store := NewStore()
	store.Add(Pet{Name: "Buddy", Species: "Dog"})
	store.Add(Pet{Name: "Whiskers", Species: "Cat"})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /pets", HandleListPets(store))
	mux.HandleFunc("GET /pets/{id}", HandleGetPet(store))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
