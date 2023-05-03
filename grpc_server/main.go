package main

import (
	codeExecutionProto "github.com/jinit24/code-executor/grpc_server/proto"
	"google.golang.org/grpc"
	"log"
	"net"
)

func main() {
	// Create the listener for the gRPC server
	listener, err := net.Listen("localhost", ":8081")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	// Create the gRPC server and register the service
	server := grpc.NewServer()
	codeExecutionProto.RegisterCodeExecutionServer(server, &CodeExecutionService{})

	// Start the server
	log.Printf("Starting gRPC server on %s\n", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
