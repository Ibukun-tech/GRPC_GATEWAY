package main

import (
	"context"
	"log"
	"sync"
	"time"

	pb "github.com/Ibukun-tech/GRPC_GATEWAY/Generated/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserServiceServer struct {
	db    InDb
	count int64
	pb.UnimplementedUserServiceServer
}

func NewUserServiceServer() *UserServiceServer {
	return &UserServiceServer{
		db: IntializeDb(),
	}
}

func (s *UserServiceServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.User, error) {
	log.Printf("creating user")
	if req.Name == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "name and email are required")
	}

	var mu sync.Mutex
	mu.Lock()
	s.count++
	defer mu.Unlock()
	user := Users{
		Id:    s.count,
		Name:  req.Name,
		Email: req.Email,
	}
	s.db = append(s.db, user)
	id := user.Id
	now := time.Now().Format(time.RFC3339)
	log.Println(&pb.User{
		Id:        id,
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: now,
	})
	return &pb.User{
		Id:        id,
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: now,
	}, nil
}

func (s *UserServiceServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	log.Println("Getting user")
	var user pb.User

	for v := range s.db {
		if s.db[v].Id == req.Id {
			user.Id = s.db[v].Id
			user.Name = s.db[v].Name
			user.Email = "-"
		}
	}

	user.CreatedAt = time.Now().Format(time.RFC3339)
	return &user, nil
}

func (s *UserServiceServer) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	log.Printf("📋 Listing users (page: %d, size: %d)", req.Page, req.PageSize)

	// YOUR LOGIC: Calculate offset
	log.Println(req.Page, req.PageSize)
	var users []*pb.User
	var total int32 = 0
	for v := range s.db {
		total++
		var user pb.User
		user.CreatedAt = time.Now().Format(time.RFC3339)
		user.Id = s.db[v].Id
		user.Email = s.db[v].Email
		user.Name = s.db[v].Name
		users = append(users, &user)
	}

	return &pb.ListUsersResponse{
		Users: users,
		Total: total,
	}, nil
}
