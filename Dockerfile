# Stage 1: Build binary
# gocv v0.43.0 requires OpenCV 4.13.0's API (e.g. the cv::aruco namespace);
# Debian/Ubuntu apt repos only ship OpenCV 4.6, which fails to compile against
# it. The hybridgroup/opencv image ships exactly the OpenCV version gocv
# expects, prebuilt, avoiding a 20+ minute from-source OpenCV build.
FROM ghcr.io/hybridgroup/opencv:4.13.0 AS builder

WORKDIR /app

# The base image already ships a Go toolchain (and the C++ toolchain/OpenCV
# headers needed to cgo-compile gocv), so nothing else to install here.

# Copy module files and fetch dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy backend codebase
COPY . .

# Compile binary (CGO is required for gocv/OpenCV bindings)
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-w -s" -o /app/server cmd/api/main.go

# Stage 2: Runner container
# Reuse the same OpenCV image so the runtime's .so versions exactly match
# what the binary was linked against in the builder stage.
FROM ghcr.io/hybridgroup/opencv:4.13.0

WORKDIR /app

# Create folder for images upload
RUN mkdir -p /app/uploads

# Copy compiled executable and the bundled face detection/recognition models
COPY --from=builder /app/server .
COPY --from=builder /app/internal/service/models ./internal/service/models

# Expose backend port
EXPOSE 8080

CMD ["./server"]
