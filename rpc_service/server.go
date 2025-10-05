package main

import (
	"log"
	"net"
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/db"
	"ticket-scoring-service/rpc_service/handlers"
	"ticket-scoring-service/rpc_service/middleware"

	pb "ticket-scoring-service/rpc_service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func StartGRPCServer() {
	cfg := config.LoadConfig()

	database, err := db.OpenConnection(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := db.CloseConnection(database); err != nil {
			log.Printf("Error closing database connection: %v", err)
		}
	}()

	lis, err := net.Listen("tcp", ":"+cfg.ServiceGRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.LoggingInterceptor()),
	)
	
	// Register the handler instead of embedding in server struct
	ratingHandler := handlers.NewRatingHandler(database)
	pb.RegisterRatingServiceServer(s, ratingHandler)
	reflection.Register(s)

	log.Printf("gRPC server is running on port %s", cfg.ServiceGRPCPort)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
