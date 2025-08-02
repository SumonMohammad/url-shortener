package main

import (
	"log"
	"net"
	"urlshortener/internal/shortener/pg"
	"urlshortener/internal/shortener/server"
	"urlshortener/internal/shortener/service"
	pb "urlshortener/pkg/grpc"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	// INIT PG layer (dummy for now)
	pgRepo := pg.NewShortenerRepository()

	// INIT Service
	svc := service.NewShortenerService(pgRepo)

	// INIT Server
	shortenerServer := server.NewShortenerServer(svc)

	// Register server
	pb.RegisterShortenerServiceServer(grpcServer, shortenerServer)

	log.Println("gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
