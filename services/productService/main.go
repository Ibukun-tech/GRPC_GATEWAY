package main

import (
	"log"
	"net"

	pb "github.com/Ibukun-tech/GRPC_GATEWAY/Generated/product"
	"google.golang.org/grpc"
)

func main() {
	log.Println("🚀 Starting Product Service...")

	grpcServer := grpc.NewServer()
	productService := NewProductServiceServer()
	pb.RegisterProductServiceServer(grpcServer, productService)

	listener, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal("Failed to listen:", err)
	}

	log.Println("✅ Product Service running on port 50052")
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal("Failed to serve:", err)
	}
}
