package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/avukadin/goapi/api"
	"github.com/avukadin/goapi/internal/middleware"
	"github.com/avukadin/goapi/internal/tools"
	"github.com/go-chi/chi/v5"
	chimiddle "github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/schema"
	logrus "github.com/sirupsen/logrus"
)

// struct that stores the dependencies
type API struct {
	db tools.DataBaseInterface
}

// API struct that injects our data
func NewAPI(db tools.DataBaseInterface) *API {
	return &API{
		db: db,
	}
}

func Handler(r *chi.Mux, api *API) {
	// Global Middleware
	r.Use(chimiddle.StripSlashes)          // Ignores trailing slashes that could break code
	r.Use(middleware.DBMiddleware(api.db)) // Makes DB available in the context for all routes

	r.Route("/account", func(router chi.Router) {
		// Middleware for /account route
		router.Use(middleware.Authorization)

		router.Get("/coins", api.getCoinBalance)
	})
}

// Uses API instead of creating new DB
func (a *API) getCoinBalance(w http.ResponseWriter, r *http.Request) {
	var params = api.CoinBalanceParams{}
	var decoder = schema.NewDecoder()
	var err error

	// Turns map of strings into a struct
	err = decoder.Decode(&params, r.URL.Query())
	if err != nil {
		logrus.Error(err)
		api.InternalErrorHandler(w)
		return
	}

	// Get account details and check for errors
	var tokenDetails *tools.CoinDetails

	tokenDetails = a.db.GetUserCoins(params.Username)
	if tokenDetails == nil {
		logrus.Warnf("User not found: %s", params.Username)
		api.RequestErrorHandler(w, errors.New("User not found")) // Sends error message
		return
	}

	var response = api.CoinBalanceResponse{
		Balance: (*tokenDetails).Coins,
		Code:    http.StatusOK,
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(response)

	if err != nil {
		logrus.Error(err)
		api.InternalErrorHandler(w)
		return
	}
}
