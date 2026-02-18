package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	grpcserver "whatsapp-go/internal/grpc"
	"whatsapp-go/internal/infrastructure/config"
	"whatsapp-go/internal/infrastructure/http/greenapi"
	"whatsapp-go/internal/infrastructure/logger"
	pb "whatsapp-go/proto"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func main() {
	l := logger.New("debug")
	cfg := config.Load()

	c := greenapi.NewClient(cfg.ApiURL, l)
	grpcSrv := grpcserver.NewServer(c, l)

	lis, err := net.Listen("tcp", ":9000")
	if err != nil {
		l.Error("failed to listen", "error", err)
		os.Exit(1)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterWhatsAppServiceServer(grpcServer, grpcSrv)
	reflection.Register(grpcServer)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		l.Info("gRPC server starting", "addr", ":9000")
		if err := grpcServer.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			l.Error("gRPC server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	l.Info("shutdown signal received")

	grpcServer.GracefulStop()
	l.Info("gRPC server stopped gracefully")
}
