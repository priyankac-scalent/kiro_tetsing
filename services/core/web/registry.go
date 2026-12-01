package web

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/kiro_testing/go.mod/pkg/server"
	userService "github.com/kiro_testing/go.mod/services/core/service"
	"github.com/kiro_testing/internal/middleware"
)

type CoreHandlerRegistryOptions struct {
	Config      *server.Config
	UserService userService.UserService
	Middleware  middleware.Middleware
}

type CoreHandlerRegistry struct {
	Options     CoreHandlerRegistryOptions
	UserService coreService.UserService
}

func NewCoreHandlerRegistry(Options CoreHandlerRegistryOptions) *CoreHandlerRegistry {
	return &CoreHandlerRegistry{Options: Options}
}

func (h *CoreHandlerRegistry) StartServer() error {
	router, err := h.registerRoutes()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("server started successfully")
	router.Run(h.Options.Config.Port)

	return nil
}

func (h *CoreHandlerRegistry) registerRoutes() (*gin.Engine, error) {
	router := gin.Default()
	router.Use(h.Options.Middleware.Access())
	router.Use(h.Options.Middleware.Cors())

	coreRouter := router.Group("core")

	userRouter := coreRouter.Group("/user")
	userRouter.POST("/", h.CreateUserHandler)
	userRouter.PATCH("/:id", h.PartialUpdateUserHandler)
	userRouter.GET("/:id", h.GetUserbyIDHandler)
	userRouter.GET("/", h.ListUserHandler)

	return router, nil
}

//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
