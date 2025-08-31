package app

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/teambee/player-sv/cmd/config"
	"github.com/teambee/player-sv/internal/repository"
	mrepo "github.com/teambee/player-sv/internal/repository/mongo"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

type App struct {
	lg  *zap.Logger
	usr *mrepo.UserRepo
	cfg *config.Config
}

func Build(lg *zap.Logger, db *mongo.Database, cfg *config.Config) *App {
	return &App{lg: lg, usr: mrepo.NewUserRepo(db), cfg: cfg}
}

func (a *App) Ready() bool { return true }

func (a *App) UserHandlers() http.Handler {
	r := chi.NewRouter()
	r.Post("/", a.createUser)
	r.Get("/{email}", a.getUser)

	return r
}

func (a *App) createUser(w http.ResponseWriter, r *http.Request) {
	type req struct {
		Email string `json:"email"`
	}

	var in req
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	u := repository.Profile{ID: uuid.NewString(), Email: in.Email, CreatedAt: time.Now().UTC()}
	if err := a.usr.Create(r.Context(), u); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(u)
}

func (a *App) getUser(w http.ResponseWriter, r *http.Request) {
	email := chi.URLParam(r, "email")
	u, err := a.usr.GetByEmail(r.Context(), email)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(u)
}
