# Use a Golang base image
FROM golang:1.17.2-alpine3.14

# Add acl package for fine-grained control on /tmp files
RUN apk add acl openjdk11 python3

# Copy the server code to the container
COPY . /app

# Set the permissions of the new user's home directory and all other directories
RUN chmod 701 /home && \
    chmod 701 /usr && \
    chmod 701 /var && \
    chmod 701 /bin && \
    chmod 701 /dev && \
    chmod 701 /etc && \
    chmod 701 /go && \
    chmod 701 /sbin && \
    chmod 701 /lib && \
    chmod 701 /media && \
    chmod 701 /mnt && \
    chmod 701 /opt && \
    chmod 701 /proc && \
    chmod 701 /root && \
    chmod 701 /run && \
    chmod 701 /usr/local && \
    chmod 701 /usr/bin && \
    chmod 701 /srv && \
    chmod 701 /usr/sbin && \
    chmod 701 /tmp && \
    chmod 701 /app

# Set the working directory to /app
WORKDIR /app/http_server

# Build the server executable
RUN go build -o server

# Expose port 8080 for incoming traffic
EXPOSE 8080

# Run the server when the container starts
CMD ["./server"]
