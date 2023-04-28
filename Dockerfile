# Use a Golang base image
FROM golang:1.17.2-alpine3.14

# Set the working directory to /app
WORKDIR /app/http_server

# Install Java and Python
RUN apk add --no-cache openjdk11 python3

# Copy the server code to the container
COPY . /app


# Build the server executable
RUN go build -o server

# Expose port 8080 for incoming traffic
EXPOSE 8080

# Run the server when the container starts
CMD ["./server"]
