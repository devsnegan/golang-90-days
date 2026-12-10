package main

import (
	"fmt"
	"log"
	"net/http"
)

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Println("Recovered from panic:", recovered)

				http.Error(
					w,
					"Internal Server Error",
					http.StatusInternalServerError,
				)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Go backend development")
}

func panicHandler(w http.ResponseWriter, r *http.Request) {
	panic("unexpected handler failure")
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/panic", panicHandler)

	server := recoveryMiddleware(mux)

	fmt.Println("Server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", server)
	if err != nil {
		log.Fatal(err)
	}
}