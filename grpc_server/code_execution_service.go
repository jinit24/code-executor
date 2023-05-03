package main

import (
	"context"
	codeExecutionProto "github.com/jinit24/code-executor/grpc_server/proto"
	"os"
	"strconv"
	"time"
)

// CodeExecutionService is the gRPC service for executing code
type CodeExecutionService struct{}

// ExecuteCode runs the code and returns the result
func (s *CodeExecutionService) ExecuteCode(ctx context.Context, req *codeExecutionProto.CodeExecuteRequest) (*codeExecutionProto.CodeExecuteResponse, error) {
	// Get the file extension based on the language
	ext, err := getFileExtension(req.Language)
	if err != nil {
		return nil, err
	}

	// Create a temporary file to hold the code
	tempFile, err := createTemporaryFile(ext)
	if err != nil {
		return nil, err
	}
	defer os.Remove(tempFile.Name()) // Clean up the temporary file
	defer tempFile.Close()

	// Write the code to the temporary file
	err = writeCodeToFile(tempFile, req.Code)
	if err != nil {
		return nil, err
	}

	// Build the command to execute based on the language
	cmd, err := buildCommand(req.Language, tempFile.Name())
	if err != nil {
		return nil, err
	}

	// Start the timer to measure execution time
	startTime := time.Now()

	// Execute the command and capture the output and any errors
	output, err := cmd.CombinedOutput()

	// Stop the timer and calculate the execution time
	duration := time.Since(startTime)

	// Create the response object
	resp := &codeExecutionProto.CodeExecuteResponse{
		Output:   string(output),
		Duration: strconv.FormatInt(int64(duration), 10),
	}
	if err != nil {
		resp.Error = err.Error()
	}

	return resp, nil
}
