package main

import (
	"log"
	"net"

	pb "github.com/Ibukun-tech/GRPC_GATEWAY/Generated/user"
	"google.golang.org/grpc"
)

func main() {
	log.Println("🚀 Starting User Service...")

	// Initialize database

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register YOUR implementation
	userService := NewUserServiceServer()
	pb.RegisterUserServiceServer(grpcServer, userService)

	// Start listening on port 50051
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal("Failed to listen:", err)
	}

	log.Println("✅ User Service running on port 50051")
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal("Failed to serve:", err)
	}
}
