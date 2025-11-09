package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/avukadin/goapi/api"
	"github.com/avukadin/goapi/internal/tools"

	"github.com/gorilla/schema"
	logrus "github.com/sirupsen/logrus"
)

func getCoinBalance(w http.ResponseWriter, r *http.Request) {
	var params = api.CoinBalanceParams{}
	var decoder *schema.Decoder = schema.NewDecoder()
	var err error

	// from values from url and set them into struct field
	err = decoder.Decode(&params, r.URL.Query())
	if err != nil {
		logrus.Error(err)
		api.InternalErrorHandler(w) // Doesn't get sent to user
		return
	}

	// Creating database interface and checking for errors
	var database *tools.DataBaseInterface
	database, err = tools.NewDatabase()
	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	// Getting Coin/Account details and checking for errors
	var tokenDetails *tools.CoinDetails
	tokenDetails = (*database).GetUserCoins(params.Username)
	if tokenDetails == nil {
		logrus.Error(err)
		api.InternalErrorHandler(w)
		return
	}

	var response = api.CoinBalanceResponse{
		Balance: (*tokenDetails).Coins,
		Code:    http.StatusOK,
	}

	w.Header().Set("Content-type", "applications/json")
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		logrus.Error(err)
		api.InternalErrorHandler(w)
		return
	}

}
