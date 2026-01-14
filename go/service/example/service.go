package example_service

import (
	"context"
	"fmt"
	"time"

	"github.com/doublejumptokyo/grpc-lambda-boilerplate/go/feature/example"
)

type ExampleServiceServer struct {
	example.UnimplementedExampleServiceServer
}

func (s *ExampleServiceServer) GetExample(ctx context.Context, in *example.GetExampleRequest) (*example.GetExampleResponse, error) {
	return &example.GetExampleResponse{
		Id:   in.Id,
		Name: "Example Name",
	}, nil
}

func (s *ExampleServiceServer) CreateExample(ctx context.Context, in *example.CreateExampleRequest) (*example.CreateExampleResponse, error) {
	id := fmt.Sprintf("example-%d", time.Now().Unix())
	return &example.CreateExampleResponse{
		Id: id,
	}, nil
}
