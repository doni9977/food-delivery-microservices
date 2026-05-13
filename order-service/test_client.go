package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"order-service/pb"
)

func main() {
	conn, err := grpc.NewClient("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer conn.Close()

	c := pb.NewOrderServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	r, err := c.CreateOrder(ctx, &pb.CreateOrderRequest{
		UserId:       "user-123",
		RestaurantId: "rest-456",
	})
	if err != nil {
		log.Fatalf("%v", err)
	}

	fmt.Printf("%s\n%s\n", r.GetOrderId(), r.GetStatus())
}
