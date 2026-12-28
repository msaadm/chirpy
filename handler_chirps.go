package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
)

func postValidateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Couldn't parse body", fmt.Errorf("decoding parameters: %w", err))
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long", nil)
		return
	}

	if len(params.Body) == 0 {
		respondWithError(w, 400, "Chirp is empty", nil)
		return
	}

	type responseVal struct {
		CleanedBody string `json:"cleaned_body"`
	}

	respBody := responseVal{
		CleanedBody: filterBadWords(params.Body),
	}

	respondWithJSON(w, 200, respBody)
}

func filterBadWords(msg string) string {

	words := strings.Split(msg, " ")
	badWords := []string{"kerfuffle", "sharbert", "fornax"}

	for i, w := range words {
		if slices.Contains(badWords, strings.ToLower(w)) {
			words[i] = "****"
		}
	}

	return strings.Join(words, " ")
}
