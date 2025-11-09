package tools

import (
	"time"
)

type mockDB struct{}

var mockLoginDetails = map[string]LoginDetails{
	"dylan": {
		AuthToken: "123ABC",
		Username:  "dylan",
	},
	"behailu": {
		AuthToken: "456DEF",
		Username:  "behailu",
	},
	"eman": {
		AuthToken: "789GHI",
		Username:  "eman",
	},
}

var mockCoinDetails = map[string]CoinDetails{
	"dylan": {
		Coins:    100,
		Username: "dylan",
	},
	"behailu": {
		Coins:    200,
		Username: "behailu",
	},
	"eman": {
		Coins:    300,
		Username: "eman",
	},
}

func (d *mockDB) GetUserCoins(username string) *CoinDetails {
	// Simulate database delay
	time.Sleep(time.Second * 1)

	var clientData = CoinDetails{}
	clientData, ok := mockCoinDetails[username]

	if !ok { // If user doesn't exist, return nothing
		return nil
	}

	return &clientData
}

func (d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	// Simulate database delay
	time.Sleep(time.Second * 1)

	var clientData = LoginDetails{}
	clientData, ok := mockLoginDetails[username]

	if !ok { // If user doesn't exist, return nothing
		return nil
	}

	return &clientData
}

// Does nothing.
func (d *mockDB) SetupDatabase() error {
	return nil

}
