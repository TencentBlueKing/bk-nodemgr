#!/bin/bash

# make sure buildx is available
echo "Make sure Docker buildx is available..."
docker buildx version || { echo "Please install Docker buildx"; exit 1; }
docker buildx create --name bk-nodemgr-jinja2-server-multiarch --platform linux/amd64,linux/arm64,linux/arm/v7 --use --bootstrap || true
docker buildx use bk-nodemgr-jinja2-server-multiarch

mkdir -p binaries

# AMD64
echo "Start to build for AMD64"
docker buildx build --platform linux/amd64 --tag bk-nodemgr-jinja2-server-builder-amd64 --load .

echo "Creating container for AMD64 and extracting binary..."
docker create --name bk-nodemgr-jinja2-server-amd64 bk-nodemgr-jinja2-server-builder-amd64
docker cp bk-nodemgr-jinja2-server-amd64:/app/dist/bk-nodemgr-jinja2-server-static ./binaries/bk-nodemgr-jinja2-server_amd64
docker rm bk-nodemgr-jinja2-server-amd64
chmod +x ./binaries/bk-nodemgr-jinja2-server_amd64

# ARM64
echo "Start to build for ARM64"
docker buildx build --platform linux/arm64 --tag bk-nodemgr-jinja2-server-builder-arm64 --load .

echo "Creating container for ARM64 and extracting binary..."
docker create --name bk-nodemgr-jinja2-server-arm64 bk-nodemgr-jinja2-server-builder-arm64
docker cp bk-nodemgr-jinja2-server-arm64:/app/dist/bk-nodemgr-jinja2-server-static ./binaries/bk-nodemgr-jinja2-server_arm64
docker rm bk-nodemgr-jinja2-server-arm64
chmod +x ./binaries/bk-nodemgr-jinja2-server_arm64

# Clean up buildx builder
docker buildx rm bk-nodemgr-jinja2-server-multiarch

echo "Successfully built！Generated the following files:"
echo "- binaries/bk-nodemgr-jinja2-server_amd64"
echo "- binaries/bk-nodemgr-jinja2-server_arm64"