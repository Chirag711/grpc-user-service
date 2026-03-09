package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "grpc-user-service/grpc-user-service/pkg/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	pb.UnimplementedUserServiceServer
}

var users = make(map[int32]string)

func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.UserResponse, error) {

	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user ID must be positive")
	}

	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name cannot be empty")
	}

	if _, exists := users[req.Id]; exists {
		return nil, status.Error(codes.AlreadyExists, "user already exists")
	}

	users[req.Id] = req.Name

	fmt.Println("User created:", req.Id, req.Name)

	return &pb.UserResponse{
		Id:   req.Id,
		Name: req.Name,
	}, nil
}

func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {

	name, exists := users[req.Id]

	if !exists {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &pb.UserResponse{
		Id:   req.Id,
		Name: name,
	}, nil
}

func (s *server) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {

	if _, exists := users[req.Id]; !exists {
		return nil, status.Error(codes.NotFound, "user does not exist")
	}

	delete(users, req.Id)

	return &pb.DeleteUserResponse{
		Message: "user deleted successfully",
	}, nil
}

func main() {

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterUserServiceServer(grpcServer, &server{})

	fmt.Println("gRPC User Server running on port 50051")

	grpcServer.Serve(lis)
}
