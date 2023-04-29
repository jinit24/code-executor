# Use a Golang base image
FROM golang:1.17.2-alpine3.14

# Add acl package for fine-grained control on /tmp files
RUN apk add acl

# Set the permissions of the new user's home directory and all other directories
#RUN chmod 555 /home && \
#    chmod 555 /usr && \
#    chmod 555 /var && \
#    chmod 555 /etc && \
#    chmod 555 /bin && \
#    chmod 555 /sbin && \
#    chmod 555 /lib && \
#    chmod 555 /opt && \
#    chmod 555 /usr/local && \
#    chmod 555 /usr/bin && \
#    chmod 555 /usr/sbin

# Set the ownership of all directories to root
#RUN #chown -R root:root /*
#
## Set the permissions of all directories to be readable and accessible only by root
#RUN chmod -R 700 /*
#
# Set the working directory to /app
WORKDIR /app/http_server

# Install Java and Python
RUN apk add openjdk11 python3

# Copy the server code to the container
COPY . /app

# Build the server executable
RUN go build -o server

# Expose port 8080 for incoming traffic
EXPOSE 8080

# Run the server when the container starts
CMD ["./server"]
