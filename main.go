package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/msaadm/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries      *database.Queries
}

func main() {
	godotenv.Load()
	const port = "8080"
	var apiCfg apiConfig

	// Connecting DB
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error occurred, while connecting with DB: %s", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Error occurred, while accessing the DB: %s", err)
	}
	apiCfg.dbQueries = database.New(db)
	log.Printf("Connection successful with Database")

	mux := http.NewServeMux()

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", getHealthz)
	mux.HandleFunc("GET /admin/metrics", apiCfg.getMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("POST /api/validate_chirp", postValidateChirp)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}

func getHealthz(responseWriter http.ResponseWriter, request *http.Request) {
	responseWriter.Header().Add("Content-Type", "text/plain; charset=utf-8")
	responseWriter.WriteHeader(200)
	responseWriter.Write([]byte("OK"))
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// before the wrapped handler
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
		// after the wrapped handler
	})

}

func (cfg *apiConfig) getMetrics(responseWriter http.ResponseWriter, request *http.Request) {
	responseWriter.Header().Add("Content-Type", "text/html; charset=utf-8")
	responseWriter.WriteHeader(200)
	fmt.Fprintf(responseWriter, `<html>
	<body>
		<h1>Welcome, Chirpy Admin</h1>
		<p>Chirpy has been visited %d times!</p>
	</body>
	</html>`, cfg.fileserverHits.Load())
}

func (cfg *apiConfig) handlerReset(responseWriter http.ResponseWriter, request *http.Request) {
	cfg.fileserverHits.Store(0)

	responseWriter.Header().Add("Content-Type", "text/plain; charset=utf-8")
	responseWriter.WriteHeader(200)
}

func postValidateChirp(responseWriter http.ResponseWriter, request *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(request.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(responseWriter, 400, "Couldn't parse body", fmt.Errorf("decoding parameters: %w", err))
		return
	}

	if len(params.Body) > 140 {
		respondWithError(responseWriter, 400, "Chirp is too long", nil)
		return
	}

	if len(params.Body) == 0 {
		respondWithError(responseWriter, 400, "Chirp is empty", nil)
		return
	}

	type responseVal struct {
		CleanedBody string `json:"cleaned_body"`
	}

	respBody := responseVal{
		CleanedBody: filterBadWords(params.Body),
	}

	respondWithJSON(responseWriter, 200, respBody)
}

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		log.Println(err)
	}

	type errorVal struct {
		Error string `json:"error"`
	}

	errorBody := errorVal{
		Error: msg,
	}

	respondWithJSON(w, code, errorBody)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		w.Write([]byte("Something went wrong"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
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
