# code-executor

## Http server

1. Works for python and java.
2. Inputs language, class_name and code. Check hello-world tests and below cURL example.
3. Creates a temp directory and executes code there and returns either error or response.
4. Added separate user for each execution

## GRPC server

1. Works for python and java.
2. But no idea on how to test this.

## To do

1. Figure out GRPC vs HTTP. Which is more suitable and better?
2. Adding security and preventing malicious code. Prevent other network calls.
3. Refactor http server code.
4. Adding metrics and logging.
5. Deployment(GCP, AWS or Azure) and kubernetes. Networking, VPC and other unknowns
6. Add tests for Docker.

## Run Steps

1. Creating temporary non-root user
   ```bash
   su execution_user
   sudo passwd --delete execution_user
   ```

2. Start http server using:
    ```bash
    cd http_server
   go build
   ./http_server
    ``` 
3. Send input:
    ```bash
   curl --location 'localhost:8080/execute' \
   --header 'Content-Type: text/plain' \
   --data '{
   "language": "java",
   "code" : "public class Main {\n  public static void main(String[] args) {\n    System.out.println(\"Hello, World!\");\n  }\n}\n",
   "class_name" : "Main"
   }'
    ```

## DockerBuild Steps:

1. Make Dockerfile using:
    ```bash
    docker build -t server .
    ```
2. Run docker using:
    ```bash
   docker run -p 8080:8080 server
   ```