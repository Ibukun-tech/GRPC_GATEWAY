package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	productPb "github.com/Ibukun-tech/GRPC_GATEWAY/Generated/product"
	userPb "github.com/Ibukun-tech/GRPC_GATEWAY/Generated/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Gateway struct {
	UserClient    userPb.UserServiceClient
	ProductClient productPb.ProductServiceClient
}

func NewGateway() *Gateway {
	// Connect to User Service
	userConn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("Failed to connect to User Service:", err)
	}

	// Connect to Product Service
	productConn, err := grpc.NewClient("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("Failed to connect to Product Service:", err)
	}

	log.Println("✅ Gateway connected to all services")

	return &Gateway{
		UserClient:    userPb.NewUserServiceClient(userConn),
		ProductClient: productPb.NewProductServiceClient(productConn),
	}
}

// ==================== USER ROUTES ====================

func (g *Gateway) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	body, _ := io.ReadAll(r.Body)
	json.Unmarshal(body, &req)

	// Call gRPC service
	user, err := g.UserClient.CreateUser(context.Background(), &userPb.CreateUserRequest{
		Name:  req.Name,
		Email: req.Email,
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (g *Gateway) GetUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract ID from URL path: /users/123
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(pathParts[2], 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Call gRPC service
	user, err := g.UserClient.GetUser(context.Background(), &userPb.GetUserRequest{
		Id: id,
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (g *Gateway) ListUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Call gRPC service
	users, err := g.UserClient.ListUsers(context.Background(), &userPb.ListUsersRequest{
		Page:     1,
		PageSize: 10,
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// ==================== PRODUCT ROUTES ====================

func (g *Gateway) CreateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		Stock       int32   `json:"stock"`
	}

	body, _ := io.ReadAll(r.Body)
	json.Unmarshal(body, &req)

	// Call gRPC service
	product, err := g.ProductClient.CreateProduct(context.Background(), &productPb.CreateProductRequest{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func (g *Gateway) GetProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(pathParts[2], 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	// Call gRPC service
	product, err := g.ProductClient.GetProduct(context.Background(), &productPb.GetProductRequest{
		Id: id,
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func (g *Gateway) ListProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Call gRPC service
	products, err := g.ProductClient.ListProducts(context.Background(), &productPb.ListProductsRequest{
		Page:     1,
		PageSize: 10,
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func main() {
	log.Println("🚀 Starting API Gateway...")

	gateway := NewGateway()

	// Register routes
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			gateway.CreateUser(w, r)
		} else {
			gateway.ListUsers(w, r)
		}
	})
	http.HandleFunc("/users/", gateway.GetUser)

	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			gateway.CreateProduct(w, r)
		} else {
			gateway.ListProducts(w, r)
		}
	})
	http.HandleFunc("/products/", gateway.GetProduct)

	log.Println("✅ API Gateway running on http://localhost:8080")
	log.Println("\n📝 Available endpoints:")
	log.Println("  POST   /users          - Create user")
	log.Println("  GET    /users          - List users")
	log.Println("  GET    /users/{id}     - Get user")
	log.Println("  POST   /products       - Create product")
	log.Println("  GET    /products       - List products")
	log.Println("  GET    /products/{id}  - Get product")
	log.Println("  POST   /orders         - Create order")
	log.Println("  GET    /orders/{id}    - Get order")

	http.ListenAndServe(":8080", nil)

}
