package main

import (
	"context"
	"fmt"
	"log"

	pb "grpc-user-service/grpc-user-service/pkg/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {

	conn, err := grpc.Dial(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	client := pb.NewUserServiceClient(conn)

	// create user
	res, err := client.CreateUser(context.Background(), &pb.CreateUserRequest{
		Id:   1,
		Name: "Chirag",
	})

	// res, err := client.GetUser(context.Background(), &pb.GetUserRequest{
	// 	Id: 1,
	// })

	if err != nil {

		st, ok := status.FromError(err)

		if ok {
			fmt.Println("gRPC Error Code:", st.Code())
			fmt.Println("gRPC Error Message:", st.Message())
		} else {
			fmt.Println("Unknown error:", err)
		}

		return
	}

	fmt.Println("User Data:", res)

	// get user
	user, err := client.GetUser(context.Background(), &pb.GetUserRequest{
		Id: 2,
	})

	if err != nil {

		st, _ := status.FromError(err)

		fmt.Println("Error Code:", st.Code())
		fmt.Println("Error Message:", st.Message())

		return
	}

	fmt.Println("User:", user)
}
