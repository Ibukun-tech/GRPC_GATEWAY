package main

import (
	"context"
	"log"
	"sync"

	pb "github.com/Ibukun-tech/GRPC_GATEWAY/Generated/product"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProductServiceServer struct {
	db    InProductDb
	count int64
	pb.UnimplementedProductServiceServer
}

func NewProductServiceServer() *ProductServiceServer {
	return &ProductServiceServer{
		db: IntializeProductDb(),
	}
}

func (s *ProductServiceServer) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.Product, error) {
	log.Printf("creating user")

	if req.Name == "" || req.Price <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid product data")
	}

	var mu sync.Mutex
	mu.Lock()
	s.count++
	defer mu.Unlock()
	product := Product{
		Id:          s.count,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       int64(req.Stock),
	}
	s.db = append(s.db, product)
	id := product.Id
	// now := time.Now().Format(time.RFC3339)
	return &pb.Product{
		Id:          id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}, nil
}

func (s *ProductServiceServer) GetUser(ctx context.Context, req *pb.GetProductRequest) (*pb.Product, error) {
	log.Println("Getting user")
	var Product pb.Product

	for v := range s.db {
		if s.db[v].Id == req.Id {
			Product.Id = s.db[v].Id
			Product.Name = s.db[v].Name
			Product.Description = s.db[v].Description
			Product.Stock = int32(s.db[v].Stock)
			Product.Price = s.db[v].Price
		}
	}

	return &Product, nil
}

func (s *ProductServiceServer) ListUsers(ctx context.Context, req *pb.ListProductsRequest) (*pb.ListProductsResponse, error) {
	log.Printf("📋 Listing users (page: %d, size: %d)", req.Page, req.PageSize)

	// YOUR LOGIC: Calculate offset
	log.Println(req.Page, req.PageSize)
	var users []*pb.Product
	var total int32 = 0
	for v := range s.db {
		total++
		var Product pb.Product
		Product.Id = s.db[v].Id
		Product.Name = s.db[v].Name
		Product.Description = s.db[v].Description
		Product.Stock = int32(s.db[v].Stock)
		Product.Price = s.db[v].Price
		users = append(users, &Product)
	}
	return &pb.ListProductsResponse{
		Products: users,
		Total:    total,
	}, nil
}
