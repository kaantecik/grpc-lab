package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"os"

	"github.com/Selfuel/pkg/db"
	"github.com/kaantecik/grpc-lab/config"
	"github.com/kaantecik/grpc-lab/internal/user"
	userspb "github.com/kaantecik/grpc-lab/pkg/proto/user"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cert, err := tls.LoadX509KeyPair("localhost+1.pem", "localhost+1-key.pem")
	if err != nil {
		logger.Fatal("failed to load certificates", zap.Error(err))
		os.Exit(1)
	}

	creds := credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{cert},
	})

	server := grpc.NewServer(grpc.Creds(creds))

	lis, err := net.Listen("tcp", cfg.Client.Port)
	if err != nil {
		logger.Fatal("failed to listen", zap.Error(err))
		os.Exit(1)
	}

	authDB, err := db.Connect(
		cfg.DB.Driver,
		cfg.DB.Username,
		cfg.DB.Password,
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Name,
		cfg.DB.Retries,
	)
	if err != nil {
		logger.Fatal("database connection error", zap.Error(err))
		os.Exit(1)
	}

	userRepository, err := user.NewRepository(authDB)
	if err != nil {
		logger.Fatal("failed to create user repository", zap.Error(err))
		os.Exit(1)
	}

	handler := user.NewHandler(userRepository)
	userspb.RegisterUserServiceServer(server, handler)

	logger.Info("server is running", zap.String("port", cfg.Client.Port))

	err = server.Serve(lis)
	if err != nil {
		logger.Fatal("failed to serve", zap.Error(err))
		os.Exit(1)
	}
}
