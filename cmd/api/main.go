package main

import (
	"fmt"
	"net/http"

	"github.com/avukadin/goapi/internal/handlers" // Update to the correct path
	"github.com/go-chi/chi/v5"
	logrus "github.com/sirupsen/logrus"
)

func main() {
	logrus.SetReportCaller(true) // Turns on
	var r *chi.Mux = chi.NewRouter()
	handlers.Handler(r) // Sets up router and endpoint definitions

	fmt.Println("Starting GO API service...")

	fmt.Println(` --
- GO API ---- `)

	err := http.ListenAndServe("localhost:8080", r)
	if err != nil { // Log any error // Log any errors starting the servers starting the server
		logrus.Error(err)
	}
}
