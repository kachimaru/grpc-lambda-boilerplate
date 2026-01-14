package main

import (
	"context"
	"log"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/doublejumptokyo/grpc-lambda-boilerplate/go/feature/example"
	example_service "github.com/doublejumptokyo/grpc-lambda-boilerplate/go/service/example"
	"github.com/doublejumptokyo/grpc-lambda-boilerplate/go/utility/interceptor"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

var adapter *httpadapter.HandlerAdapter

func init() {
	mux := runtime.NewServeMux()
	ctx := context.Background()
	
	err := example.RegisterExampleServiceHandlerServer(ctx, mux, &example_service.ExampleServiceServer{})
	if err != nil {
		log.Fatal(err)
	}
	
	adapter = interceptor.HttpAdapterWithMiddlewares(mux)
}

func Handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if req.HTTPMethod == "OPTIONS" {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusOK,
			Headers: map[string]string{
				"Access-Control-Allow-Origin":  req.Headers["origin"],
				"Access-Control-Allow-Methods": "GET, POST, OPTIONS",
				"Access-Control-Allow-Headers": "Content-Type",
			},
		}, nil
	}
	
	res, err := adapter.ProxyWithContext(ctx, req)
	if err != nil {
		return events.APIGatewayProxyResponse{}, err
	}
	
	res.Headers = map[string]string{
		"Content-Type":                "application/json",
		"Access-Control-Allow-Origin": req.Headers["origin"],
	}
	
	return res, nil
}

func main() {
	lambda.Start(Handler)
}
