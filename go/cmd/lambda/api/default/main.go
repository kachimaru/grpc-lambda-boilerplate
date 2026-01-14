package main

import (
	"context"
	"log"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/doublejumptokyo/grpc-lambda-boilerplate/go/feature/example"
	example_service "github.com/doublejumptokyo/grpc-lambda-boilerplate/go/service/example"
	"github.com/doublejumptokyo/grpc-lambda-boilerplate/go/utility/interceptor"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

var adapter *httpadapter.HandlerAdapterV2

func init() {
	mux := runtime.NewServeMux()
	ctx := context.Background()

	err := example.RegisterExampleServiceHandlerServer(ctx, mux, &example_service.ExampleServiceServer{})
	if err != nil {
		log.Fatal(err)
	}

	adapter = interceptor.HttpAdapterWithMiddlewares(mux)
}

func Handler(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if req.RequestContext.HTTP.Method == "OPTIONS" {
		origin := ""
		if req.Headers != nil {
			origin = req.Headers["origin"]
		}
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 200,
			Headers: map[string]string{
				"Access-Control-Allow-Origin":  origin,
				"Access-Control-Allow-Methods": "GET, POST, OPTIONS",
				"Access-Control-Allow-Headers": "Content-Type",
			},
		}, nil
	}

	res, err := adapter.ProxyWithContext(ctx, req)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, err
	}

	origin := ""
	if req.Headers != nil {
		origin = req.Headers["origin"]
	}

	if res.Headers == nil {
		res.Headers = make(map[string]string)
	}
	res.Headers["Content-Type"] = "application/json"
	res.Headers["Access-Control-Allow-Origin"] = origin

	return res, nil
}

func main() {
	lambda.Start(Handler)
}
