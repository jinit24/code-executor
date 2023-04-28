1. Generate pb.go using:
    ```bash
    protoc -I proto/ proto/codeExecution.proto --go_out=plugins=grpc:./proto
    ```

2. Build using:
    ```bash
    go build
    ```

3. Run using
    ```bash
    ./grpc_server
    ```