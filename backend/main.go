package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("rooming it up!")

	http.HandleFunc("POST /api/rooms", roomCreate)
	http.HandleFunc("GET /api/rooms/{id}", roomGetId)
	http.HandleFunc("POST /api/rooms/{id}/join", roomJoinId)
	http.HandleFunc("GET /api/rooms/{id}/token/{token}/listen", roomListen)
	http.HandleFunc("POST /api/rooms/{id}/token/{token}/start", roomStart)
	http.HandleFunc("POST /api/rooms/{id}/token/{token}/end", roomEnd)
	http.HandleFunc("POST /api/rooms/{id}/token/{token}/guess", roomGuess)

	// background fourier route
	coeffs := computeAllCoefficients(thing, 10)
	jcoeffs := encodableCoefficients(coeffs)
	http.HandleFunc("GET /api/coefficients", func(w http.ResponseWriter, r *http.Request) {
		jsonResp(w, jcoeffs)
	})

	http.ListenAndServe("0.0.0.0:3233", nil)
}
