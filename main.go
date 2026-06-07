package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"practice/internal/auth"
	"practice/internal/database"
	"strings"
	"sync/atomic"
	"time"

	// "github.com/alexedwards/argon2id"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func readiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	w.Write([]byte("OK"))
}

type apiconfig struct {
	platform       string
	fileServerHits atomic.Int32
	dbQueries      *database.Queries
	Secret         string
	Polka          string
}

type DatabaseReturn struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	EmailID     string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

type LoginReturn struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	EmailID      string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

type reqBody struct {
	Password  string `json:"password"`
	UserEmail string `json:"email"`
	ExpiresIn *int   `json:"expires_in_seconds"`
}

func (cfg *apiconfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiconfig) handlingNum(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	hits := cfg.fileServerHits.Load()
	fmt.Fprintf(w, `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, hits)

}

func (cfg *apiconfig) reseter(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	cfg.fileServerHits.Swap(0)
	fmt.Fprintf(w, "Hits: %d", cfg.fileServerHits.Load())
}

func apiwork(w http.ResponseWriter, r *http.Request) {

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

type errorMessage struct {
	Error string `json:"error"`
}
type response struct {
	Id        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Content   string    `json:"body"`
	UserId    uuid.UUID `json:"user_id"`
}

func (cfg *apiconfig) validate(w http.ResponseWriter, r *http.Request) {

	bear, eor := auth.GetBearerToken(r.Header)
	if eor != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	valid, eor := auth.ValidateJWT(bear, cfg.Secret)
	if eor != nil {
		fmt.Println("ValidateJWT error:", eor)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	type requestBody struct {
		Content string `json:"body"`
	}
	decoder := json.NewDecoder(r.Body)
	req := requestBody{}
	if err := decoder.Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(errorMessage{
			Error: "Something Went Wrong",
		})
		return
	}
	if len(req.Content) <= 140 {
		w.WriteHeader(http.StatusCreated)
		req.Content = profane(req.Content)
		data, e := cfg.dbQueries.InsertChip(r.Context(), database.InsertChipParams{
			Body:   req.Content,
			UserID: valid,
		})
		if e != nil {
			fmt.Println("InsertChip error:", e)
			http.Error(w, e.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(response{
			Id:        data.ID,
			CreatedAt: data.CreatedAt,
			UpdatedAt: data.UpdatedAt,
			Content:   data.Body,
			UserId:    data.UserID,
		})
		return
	}
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(errorMessage{
		Error: "Chirp is too long",
	})

}

func profane(content string) string {
	ast := map[string]bool{
		"kerfuffle": true,
		"sharbert":  true,
		"fornax":    true,
	}
	words := strings.Split(content, " ")
	for i, word := range words {
		if ast[strings.ToLower(word)] {
			words[i] = "****"
		}
	}
	content = strings.Join(words, " ")
	return content
}

func (cfg *apiconfig) UserCreation(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	data := reqBody{}
	err := decoder.Decode(&data)
	if err != nil {
		w.WriteHeader(http.StatusConflict)
		return
	}
	pass, er := auth.HashPassword(data.Password)
	if er != nil {
		w.WriteHeader(http.StatusNotImplemented)
		return
	}
	userData, e := cfg.dbQueries.CreateUsers(r.Context(), database.CreateUsersParams{
		HashedPassword: pass,
		Email:          data.UserEmail,
	})
	if e != nil {
		w.WriteHeader(http.StatusBadRequest)
		http.Error(w, e.Error(), http.StatusBadRequest)
		return
	}
	resp := DatabaseReturn{
		ID:          userData.ID,
		CreatedAt:   userData.CreatedAt,
		UpdatedAt:   userData.UpdatedAt,
		EmailID:     userData.Email,
		IsChirpyRed: userData.IsChirpyRed.Bool,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(&resp)
}

func (cfg *apiconfig) UserDeletion(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	err := cfg.dbQueries.DeleteUsers(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (cfg *apiconfig) retrieveChirps(w http.ResponseWriter, r *http.Request) {
	// Fix: Use "chirpID" instead of "chirpID1" to match the route pattern
	w.Header().Set("Content-Type", "application/json")
	path, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	data, err := cfg.dbQueries.GetChirps(r.Context(), path)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	resp := response{
		Id:        data.ID,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
		Content:   data.Body,
		UserId:    data.UserID,
	}
	// result = append(result, resp)

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

func (cfg *apiconfig) Login(w http.ResponseWriter, r *http.Request) {
	data := reqBody{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&data)
	if err != nil {
		w.WriteHeader(http.StatusNotImplemented)
		return
	}
	user, er := cfg.dbQueries.ReturnExistingUser(r.Context(), data.UserEmail)
	if er != nil {
		w.WriteHeader(http.StatusExpectationFailed)
		return
	}
	val, e := auth.CheckPasswordHash(data.Password, user.HashedPassword)

	if e != nil || !val {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	tokenVal, eor := auth.MakeJWT(user.ID, cfg.Secret, time.Hour)
	if eor != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	refreshToken := auth.MakeRefreshToken()
	now := time.Now().UTC()

	_, err = cfg.dbQueries.CreateRefreshToken(
		r.Context(),
		database.CreateRefreshTokenParams{
			Token:     refreshToken,
			CreatedAt: now,
			UpdatedAt: now,
			UserID:    user.ID,
			ExpiresAt: now.Add(60 * 24 * time.Hour),
		},
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	returnBody := LoginReturn{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		EmailID:      user.Email,
		Token:        tokenVal,
		RefreshToken: refreshToken,
		IsChirpyRed:  user.IsChirpyRed.Bool,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(returnBody)
}

func (cfg *apiconfig) RefreshRetrieve(w http.ResponseWriter, r *http.Request) {
	authToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusBadGateway)
		return
	}

	dbReturn, err := cfg.dbQueries.GetRefreshToken(r.Context(), authToken)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if dbReturn.RevokedAt.Valid || dbReturn.ExpiresAt.Before(time.Now()) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	type returnJson struct {
		Token string `json:"token"`
	}
	jsonReturn := returnJson{}
	jsonReturn.Token, err = auth.MakeJWT(dbReturn.UserID, cfg.Secret, time.Hour)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jsonReturn)
}

func (cfg *apiconfig) RevokeJWT(w http.ResponseWriter, r *http.Request) {
	tokenVal, err := auth.GetBearerToken(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusExpectationFailed)
		return
	}
	err = cfg.dbQueries.RevokeToken(r.Context(), tokenVal)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiconfig) UpdateUser(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	valid, err := auth.ValidateJWT(token, cfg.Secret)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	req := reqBody{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	password, err := auth.HashPassword(req.Password)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	err = cfg.dbQueries.UpdateEmail(r.Context(), database.UpdateEmailParams{
		Email:          req.UserEmail,
		HashedPassword: password,
		ID:             valid,
	})
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	type updateResponse struct {
		EmailID string `json:"email"`
	}
	upr := updateResponse{
		EmailID: req.UserEmail,
	}
	json.NewEncoder(w).Encode(upr)
}

func (cfg *apiconfig) DeleteChirps(w http.ResponseWriter, r *http.Request) {
	chirp, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	id, err := auth.ValidateJWT(token, cfg.Secret)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	dbReturn, err := cfg.dbQueries.GetChirps(r.Context(), chirp)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if dbReturn.UserID != id {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	err = cfg.dbQueries.DeleteChripsByID(r.Context(), chirp)
	if err != nil {
		w.WriteHeader(http.StatusExpectationFailed)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}

func (cfg *apiconfig) WebHooker(w http.ResponseWriter, r *http.Request) {

	api, er := auth.GetAPI(r.Header)
	if er != nil || api != cfg.Polka {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	type userData struct {
		Id uuid.UUID `json:"user_id"`
	}
	type event struct {
		Data string   `json:"event"`
		User userData `json:"data"`
	}
	req := event{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if req.Data != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, err := uuid.Parse(req.User.Id.String())
	if err != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if err = cfg.dbQueries.UpdateRed(r.Context(), userID); err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	w.Header().Set("Content-Type", "application/json")
}

func main() {

	//variables
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	key := os.Getenv("SECRET")
	db, err := sql.Open("postgres", dbURL)
	mux := http.NewServeMux()
	api := apiconfig{}
	api.platform = os.Getenv("PLATFORM")
	api.dbQueries = database.New(db)
	api.Secret = key
	api.Polka = os.Getenv("POLKA_KEY")

	//mux handlers
	mux.Handle("/app/", api.middlewareMetricsInc(http.StripPrefix("/app/", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /admin/metrics", api.handlingNum)
	mux.HandleFunc("GET /api/healthz", apiwork)

	//POST
	mux.HandleFunc("GET /api/chirps/{chirpID}", api.retrieveChirps)
	mux.HandleFunc("POST /api/chirps", api.validate)
	mux.HandleFunc("POST /api/users", api.UserCreation)
	mux.HandleFunc("POST /api/login", api.Login)
	mux.HandleFunc("POST /api/refresh", api.RefreshRetrieve)
	mux.HandleFunc("POST /api/revoke", api.RevokeJWT)
	mux.HandleFunc("POST /admin/reset", api.UserDeletion)
	mux.HandleFunc("POST /api/polka/webhooks", api.WebHooker)

	//PUT
	mux.HandleFunc("PUT /api/users", api.UpdateUser)

	//DELETE
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", api.DeleteChirps)

	//server
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	log.Print("Server is Created")
	er := server.ListenAndServe()

	if er != nil {
		log.Println(err)
	}

}
