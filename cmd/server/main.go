package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	mediav1 "github.com/protobuf-multigit-poc/media-service/pkg/gen/media/v1"
	"github.com/protobuf-multigit-poc/media-service/pkg/service"
)

func main() {
	log.Println("Starting Media Streaming Service...")

	// Create listener
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	// Create gRPC server
	s := grpc.NewServer()

	// Register service
	mediaService := service.NewMediaService()
	mediav1.RegisterMediaStreamingServiceServer(s, mediaService)

	// Register reflection service for debugging
	reflection.Register(s)

	log.Println("Media Streaming Service listening on :50052")
	log.Println("Press Ctrl+C to stop the server")

	// Start server
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
