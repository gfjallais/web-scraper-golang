package main

import "net/http"

func handlerReadiness(w http.ResponseWriter, R *http.Request) {
	respondWithJSON(w, 200, struct{}{})
}
