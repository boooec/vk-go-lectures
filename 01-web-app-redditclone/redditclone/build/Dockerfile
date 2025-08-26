# Use an official Golang runtime as a parent image
FROM golang:1.16-buster AS build

# Install Git and other dependencies
RUN apt-get update && apt-get install -y git

# Set the current working directory inside the container
WORKDIR /app

# Copy the code from the host into the container
COPY . .

# Build the Go application
RUN go mod download && go build -o ./build/redditclone ./cmd/redditclone/main.go

# Use an official Redis runtime as a parent image
FROM redis:6.2-alpine

# Use an official MongoDB runtime as a parent image
FROM mongo:5.0.5-bionic

# Use an official MySQL runtime as a parent image
FROM mysql:8.0.26

# Set environment variables for MySQL
ENV MYSQL_ROOT_PASSWORD=123123123
ENV MYSQL_DATABASE=redditclone

# Copy the SQL script to create the database
COPY ./build/init.sql /docker-entrypoint-initdb.d/init.sql

# Copy the application binary from the build container to this container
COPY --from=build /app/build/redditclone /usr/local/bin/redditclone

# Set the working directory to /usr/local/bin
WORKDIR /usr/local/bin

# Copy the static files to the working directory
COPY ./static /usr/local/bin/static

# Expose port 8080
EXPOSE 8080

# Start the application when the container starts
CMD ["redditclone"]
