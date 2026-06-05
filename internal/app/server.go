package app

import (
	"context"
	"log"

	pb "github.com/cnnrl/gtrain/internal/gen/gtrain/v1"
)

type Server struct {
	pb.UnimplementedGtrainServiceServer
}

func (s *Server) ProviderApply(_ context.Context, req *pb.ProviderApplyRequest) (*pb.ProviderApplyResponse, error) {
	log.Println("received provider/apply")

	return &pb.ProviderApplyResponse{ProAppRes: "received"}, nil
}

func (s *Server) ConsumerApply(_ context.Context, req *pb.ConsumerApplyRequest) (*pb.ConsumerApplyResponse, error) {
	log.Println("received consumer/apply")

	return &pb.ConsumerApplyResponse{ConsAppReq: "received"}, nil
}
