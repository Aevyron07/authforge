package main

import (
	"authforge/internals/database"
	"authforge/internals/handlers"
	"authforge/internals/middleware"
	"authforge/internals/redis"
	"authforge/internals/repositories"
	"authforge/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {	
	err := godotenv.Load()
    if err != nil {
        panic(err)
    }	
	gin.SetMode(gin.ReleaseMode)
	db, err := database.Connect()
	if err != nil {
		panic(err)
	}
	rdb,err := redis.Connect()
	if err != nil {
		panic(err)
	}

	defer db.Close()
	r:= gin.Default()

	userRepo := repositories.NewUserRepo(db)
	sessionRepo:= repositories.NewSessionRepo(rdb)
	ratelimitRepo:= repositories.NewRateLimitRepo(rdb)
	verifyemailRepo:= repositories.NewVerificationRepo(rdb)
	resetpasswordRepo:= repositories.NewResetPasswordRepo(rdb)
	authService := services.NewAuthService(userRepo,sessionRepo,ratelimitRepo,verifyemailRepo,resetpasswordRepo)

	authHandler := handlers.NewAuthHandler(authService)	


	r.POST("/auth/v1/register",authHandler.Register)
	r.POST("/auth/v1/login",authHandler.Login)
	r.POST("/auth/v1/refresh",authHandler.Refresh)
	r.POST("/auth/v1/logout",authHandler.Logout)
	r.GET("/auth/v1/verify-email",authHandler.VerifyEmail)
	r.POST("/auth/v1/forgot-password",authHandler.ForgotPassword)
	r.POST("/reset-password",authHandler.ResetPassword)
	protected := r.Group("/")
	protected.Use(middlewares.AuthMiddleware())

	

	r.Run()

}