package main

import (
	"log"
	"net"

	"github.com/cnnrl/gtrain/internal/app"
	pb "github.com/cnnrl/gtrain/internal/gen/gtrain/v1"
	"google.golang.org/grpc"
)

func main() {
	grpcServer := grpc.NewServer()
	pb.RegisterGtrainServiceServer(grpcServer, &app.Server{})

	lis, err := net.Listen("tcp", "localhost:5001")
	if err != nil {
		log.Fatalf("could not listen!")
	}

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("could not serve!")
	}

}
