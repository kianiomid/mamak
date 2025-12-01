package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kianiomid/mamak/src/data/memory"
	"github.com/kianiomid/mamak/src/domain/services"
	"github.com/kianiomid/mamak/src/presentation/http/handlers"
)

func (s *HttpServer) setSessionRoutes(router *gin.RouterGroup) {
	sessionRepository := memory.NewMemorySessionRepo()
	sessionService := services.NewSessionService(sessionRepository)
	sessionHandler := handlers.NewSessionHandler(sessionService)

	router.POST("/:childId/sessions", sessionHandler.RecordSession)
	router.GET("/:childId/summary", sessionHandler.GetSummary)
}
