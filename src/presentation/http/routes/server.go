package routes

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/kianiomid/mamak/configs"
	"github.com/kianiomid/mamak/src/presentation/http/middlewares"
	"github.com/sirupsen/logrus"
	"net"
	"net/http"
)

type HTTP interface {
	Start() error
	Stop(ctx context.Context) error
}

func (s *HttpServer) Start() error {
	var err error

	address := fmt.Sprintf(":%s", s.Config.App.Port)
	// Initialize the http.Server
	s.httpServer = &http.Server{
		Addr:    address,
		Handler: s.registerRoutes(),
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	logrus.WithFields(logrus.Fields{
		"http_started_at": address,
		"app_env":         s.Config.App.Env,
	}).Info("HTTP server started")

	// serve http
	s.serve(listener, s.httpServer.Handler)

	return nil
}

func (s *HttpServer) serve(listener net.Listener, handlers http.Handler) {
	go func() {
		if err := http.Serve(listener, handlers); err != nil {
			logrus.WithFields(logrus.Fields{
				"err": err,
			}).Panic("failed to serve http")
		}
	}()
}

func (s *HttpServer) Stop(ctx context.Context) error {
	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			return err
		}
		logrus.Info("HTTP server has been stopped gracefully")
	}

	return nil
}

const (
	ReleaseMode = "release"
	DebugMode   = "debug"
)

type HttpServer struct {
	Config     configs.Config
	httpServer *http.Server
}

func NewHttpServer(config configs.Config /*, db *gorm.DB, cache *cache.RedisCacheDriver[any]*/) *HttpServer {
	return &HttpServer{
		Config: config,
	}
}

func (s *HttpServer) registerRoutes() http.Handler {
	mode := ReleaseMode
	if s.Config.App.Debug {
		mode = DebugMode
	}

	gin.SetMode(mode)

	engine := gin.New()
	engine.Use(middlewares.Cors(s.Config))

	api := engine.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			s.setSessionRoutes(v1.Group("children"))
		}
	}

	return engine
}
