package httpapi

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lzdach/idc-platform/internal/user"
)

// RegistrationService creates user accounts.
type RegistrationService interface {
	Register(ctx context.Context, email, password string) (user.User, error)
}

// NewRouter creates the public HTTP router for the API service.
func NewRouter(registrationServices ...RegistrationService) *gin.Engine {
	router := gin.New()
	router.GET("/healthz", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	if len(registrationServices) == 1 && registrationServices[0] != nil {
		registerRoutes(router, registrationServices[0])
	}

	return router
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerResponse struct {
	ID     uint64 `json:"id"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

func registerRoutes(router *gin.Engine, service RegistrationService) {
	router.POST("/api/v1/auth/register", func(context *gin.Context) {
		var request registerRequest
		if err := context.ShouldBindJSON(&request); err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request body"})
			return
		}

		registered, err := service.Register(context.Request.Context(), request.Email, request.Password)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		context.JSON(http.StatusCreated, registerResponse{
			ID:     registered.ID,
			Email:  registered.Email,
			Status: registered.Status,
		})
	})
}
