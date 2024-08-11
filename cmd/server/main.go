package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"os"

	userspb "github.com/kaantecik/grpc-lab/pkg/proto/user"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cert, err := os.ReadFile("localhost+1.pem")
	if err != nil {
		logger.Fatal("failed to read certificate", zap.Error(err))
		os.Exit(1)
	}

	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(cert)

	creds := credentials.NewTLS(&tls.Config{
		RootCAs: caCertPool,
	})

	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(creds))
	if err != nil {
		logger.Fatal("failed to dial server", zap.Error(err))
	}
	defer conn.Close()

	client := userspb.NewUserServiceClient(conn)

	resp, err := client.ListUsers(context.TODO(), &userspb.ListUsersRequest{
		Page:    1,
		PerPage: 10,
	})
	if err != nil {
		logger.Fatal("failed to list users", zap.Error(err))
		os.Exit(1)
	}

	for _, user := range resp.Users {
		logger.Info("user", zap.String("id", user.Id))
	}

	//user, err := client.CreateUser(context.TODO(), &userspb.CreateUserRequest{
	//	FirstName: "John",
	//	LastName:  "Doe",
	//	Email:     "john@doe.com",
	//	Password:  "password",
	//})
	//if err != nil {
	//	logger.Fatal("failed to create user", zap.Error(err))
	//}

	// logger.Info("user created", zap.String("id", user.Id))
}
