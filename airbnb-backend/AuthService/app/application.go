package app

import (
	dbConfig "AuthService/config/db"
	config "AuthService/config/env"
	"AuthService/controllers"
	repo "AuthService/db/repositories"
	"AuthService/router"
	"AuthService/services"
	"fmt"
	"net/http"
	"time"
)

type Config struct {
	Port string
}

type Application struct {
	Config Config
}

func SetConfig() Config {
	port := config.GetString("PORT", ":3000")
	return Config{Port: port}
}

func NewApplication(cfg Config) *Application {
	return &Application{Config: cfg}
}

func (app *Application) Run() error {
	db, err := dbConfig.SetupDB()
	if err != nil {
		fmt.Println("❌ Failed to connect to PostgreSQL:", err)
		return err
	}
	fmt.Println("✅ Database connected successfully")

	ur := repo.NewUserRepository(db)
	rr := repo.NewRoleRepository(db)
	rpr := repo.NewRolePermissionRepository(db)
	urr := repo.NewUserRoleRepository(db)

	us := services.NewUserService(ur)
	rs := services.NewRoleService(rr, rpr, urr)

	uc := controllers.NewUserController(us)
	rc := controllers.NewRoleController(rs)

	uRouter := router.NewUserRouter(uc)
	rRouter := router.NewRoleRouter(rc)

	server := &http.Server{
		Addr:         app.Config.Port,
		Handler:      router.SetupRouter(uRouter, rRouter),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Println("🚀 Starting server on", app.Config.Port)
	return server.ListenAndServe()
}
