package main

import (
	"fmt"
	"k-link/src/config"
	"k-link/src/route"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		panic("Invalid load .env file")
	}

	config.ConnectDB()

	e := echo.New()
	hostName := os.Getenv("HOSTNAME")
	port := os.Getenv("PORT")
	address := hostName + ":" + port

	route.RouteInit(e.Group("/api"))

	fmt.Println("Server starting at", address)
	e.Logger.Fatal(e.Start(address))
}
