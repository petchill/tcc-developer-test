package main

import (
	"log"
	"net/http"
	"os"

	"tcc-developer-test-backend/model"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func main() {

	godotenv.Load()

	config := model.Config{
		MSSQL_CONNECTION: os.Getenv("MSSQL_CONNECTION"),
	}

	dsn := config.MSSQL_CONNECTION
	_, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Database Connection Fail: ", err)
	}

	e := echo.New()

	e.GET("/healthz", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Hello, World!")
	})

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}

}
