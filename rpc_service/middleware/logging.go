package middleware

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
)

// LoggingInterceptor logs all gRPC requests with timing
func LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		
		resp, err := handler(ctx, req)
		
		duration := time.Since(start)
		status := "success"
		if err != nil {
			status = "error"
		}
		
		log.Printf("gRPC %s - %s - %v - %s", info.FullMethod, status, duration, err)
		
		return resp, err
	}
}