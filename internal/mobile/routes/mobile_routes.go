package routes

import (
	"os"

	"github.com/gin-gonic/gin"

	"Vet-Unificado/internal/mobile/handlers"
	"Vet-Unificado/internal/mobile/middleware"
	"Vet-Unificado/internal/mobile/services"
)

func RegisterMobileRoutes(router *gin.Engine) {
	authHandler := handlers.NewAuthHandler()
	meHandler := handlers.NewMeHandler()
	petsHandler := handlers.NewPetsHandler()

	tokenService := services.NewTokenService(
		os.Getenv("MOBILE_ACCESS_SECRET"),
		os.Getenv("MOBILE_REFRESH_SECRET"),
	)

	mobile := router.Group("/api/mobile/v1")
	{
		auth := mobile.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.Refresh)
			auth.POST("/logout", authHandler.Logout)
		}

		protected := mobile.Group("")
		protected.Use(middleware.MobileAuth(tokenService))
		{
			protected.GET("/me", meHandler.Me)
			protected.GET("/pets", petsHandler.GetMyPets)
			protected.GET("/pets/:uid", petsHandler.GetPetDetail)
			protected.POST("/pets", petsHandler.CreatePet)
			protected.PUT("/pets/:uid", petsHandler.UpdatePet)
			protected.PATCH("/pets/:uid/location", petsHandler.UpdatePetLocation)
			protected.PATCH("/pets/:uid/lost", petsHandler.UpdateLostStatus)
		}
	}
}
