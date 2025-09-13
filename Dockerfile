FROM golang:1.22-alpine

# Set the current directory
WORKDIR /app

# Copy the application
COPY app/ .

# Download and Cache dependencies
RUN go mod download

# Run go mod tidy to ensure go.sum is accurate
RUN go mod tidy

# Build the GO APP
RUN CGO_ENABLED=0 GOOS=linux go build -o /aws-cloud-practicioner

RUN echo "Contents of /app after build:" && ls -la /app

# Expose the port
EXPOSE 45000

# Command to run the executable
CMD ["/aws-cloud-practicioner"]