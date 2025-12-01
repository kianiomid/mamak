package main

import (
	"context"
	"github.com/kianiomid/mamak/configs"
	"github.com/kianiomid/mamak/src/presentation/http/routes"
	"github.com/sirupsen/logrus"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// load configuration
	config := configs.GetConfig()

	defer func() {
		if r := recover(); r != nil {
			logrus.WithFields(logrus.Fields{
				"err": r,
			}).Error("recovered")
		}
	}()

	// initialize HTTP server
	httpserver := routes.NewHttpServer(config)

	// start HTTP server
	err := httpserver.Start()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"err": err,
		}).Panic("unable to start HTTP server")
	}

	// wait for ctrl+c to exit
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)
	<-ch

	// call gracefully shut down
	g := &GracefullyShutDown{
		HttpServer: httpserver,
	}
	g.gracefullyShutDown()
}

type GracefullyShutDown struct {
	HttpServer *routes.HttpServer
}

func (s *GracefullyShutDown) gracefullyShutDown() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// stop HTTP server
	if err := s.HttpServer.Stop(ctx); err != nil {
		logrus.WithFields(logrus.Fields{
			"err": err,
		}).Panic("failed to stop http server")
	}
}
