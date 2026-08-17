# Docker verification

The official Go image keeps the complete toolchain. Dependencies and the project are built before runtime module access is disabled. Run `bash build_benzhi_docker.sh ygw-go-08-05 linux/amd64` or use `linux/arm64`, then `docker run --rm ygw-go-08-05 go test ./...`.
