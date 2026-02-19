package main

import (
	"log"
	"net/http"
	"os"

	"tcc-developer-test-backend/model"

	_h "tcc-developer-test-backend/handler"
	_r "tcc-developer-test-backend/repository"
	_s "tcc-developer-test-backend/service"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func main() {

	godotenv.Load()

	config := model.Config{
		MSSQL_CONNECTION: os.Getenv("MSSQL_CONNECTION"),
	}

	dsn := config.MSSQL_CONNECTION
	db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Database Connection Fail: ", err)
	}

	e := echo.New()
	e.Use(middleware.CORS("http://localhost:5173"))
	e.Pre(middleware.RemoveTrailingSlash())

	questionRepo := _r.NewQuestionRepository(db)
	questionService := _s.NewQuestionService(questionRepo)
	questionHandler := _h.NewQuestionHandler(questionService)

	questionHandler.RegisterRoutes(e)

	e.GET("/healthz", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Hello, World!")
	})

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}

}
