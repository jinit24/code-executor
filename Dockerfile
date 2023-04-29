# Use a Golang base image
FROM golang:1.17.2-alpine3.14

# Add acl package for fine-grained control on /tmp files
RUN apk add acl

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
    chmod 701 /tmp

# Set the ownership of all directories to root
#RUN #chown -R root:root /*
#
## Set the permissions of all directories to be readable and accessible only by root
RUN #chmod -R 701 /*
#
# Set the working directory to /app
WORKDIR /app/http_server

# Install Java and Python
RUN apk add openjdk11 python3

# Copy the server code to the container
COPY . /app

RUN chmod 701 /app

# Build the server executable
RUN go build -o server

# Expose port 8080 for incoming traffic
EXPOSE 8080

# Run the server when the container starts
CMD ["./server"]
