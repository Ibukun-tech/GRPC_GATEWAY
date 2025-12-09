# gRPC API Gateway

This project implements a gRPC API Gateway in Go, providing a unified HTTP interface to interact with various backend gRPC microservices (User, Product, and Order). It serves as an educational example to demonstrate how to build an API Gateway that translates HTTP requests into gRPC calls and vice-versa.

## Features

- **HTTP to gRPC Translation**: Seamlessly converts incoming HTTP requests into appropriate gRPC service calls.
- **Service Aggregation**: Consolidates multiple gRPC microservices (User, Product, Order) under a single HTTP entry point.
- **Error Handling**: Provides structured error responses for both HTTP and gRPC communication.
- **Clear Routing**: Defines distinct HTTP endpoints for different microservice operations.

## Getting Started

Follow these instructions to get a copy of the project up and running on your local machine for development and testing purposes.

### Prerequisites

To run this project, you need:

- **Go**: Version 1.16 or higher
- **Protocol Buffers Compiler (`protoc`)**: [Installation Guide](https://grpc.io/docs/protoc-installation/)
- **gRPC Go Plugin**:
  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  ```

### Installation and Running

1. **Clone the repository:**

   ```bash
   git clone github.com/Ibukun-tech/GRPC_GATEWAY
   cd Grpc_Gateway
   ```

2. **Generate gRPC Stubs:**
   Ensure you have the `proto` files for your services (`product.proto`, `user.proto`, `order.proto`).
   Navigate to the root directory of your project and run the following command to generate the Go stubs for gRPC:

   ```bash
   # Example for product service, repeat for user and order
   protoc --go_out=./Generated/product --go_opt=paths=source_relative \
          --go-grpc_out=./Generated/product --go-grpc_opt=paths=source_relative \
          proto/product/product.proto
   ```
   *Note: You'll need to adjust the paths and proto file names according to your project structure.*

3. **Run the Microservices:**
   Before running the API Gateway, you need to start the individual gRPC microservices (User, Product, Order). Each service typically has its own `main.go` file.

   Example for User Service:
   ```bash
   cd services/userService
   go run main.go
   ```
   Repeat this for `productService` and `orderService` in separate terminal windows.

4. **Run the API Gateway:**

   ```bash
   go run main.go
   ```

   The API Gateway will start on `http://localhost:8080`.

## API Endpoints

The gateway exposes the following HTTP endpoints:

- **User Service:**
  - `POST /users`: Create a new user.
  - `GET /users`: List all users.
  - `GET /users/{id}`: Retrieve a user by ID.

- **Product Service:**
  - `POST /products`: Create a new product.
  - `GET /products`: List all products.
  - `GET /products/{id}`: Retrieve a product by ID.


## Project Structure

```
.
├── Generated/             # Generated gRPC protobuf stubs
│   ├── product/
│   ├── user/
│   └── order/
├── proto/                 # Protocol Buffer definitions
│   ├── product/
│   ├── user/
│   └── order/
├── services/              # Individual gRPC microservices
│   ├── productService/
│   ├── userService/
│   └── orderService/
└── main.go                # Main API Gateway application
```

## Technologies Used

- **Go**: Programming language
- **gRPC**: High-performance, open-source universal RPC framework
- **Protocol Buffers**: Language-neutral, platform-neutral, extensible mechanism for serializing structured data.