#!/bin/bash

# Ensure the script exits immediately when any command fails.
set -e

# The first argument is the image name, defaulting to "my-project".
IMAGE_NAME=${1:-my-project}

# The second argument is the target platform, defaulting to linux/amd64.
DOCKER_PLATFORM=${2:-linux/amd64}

# Use the evaluation Dockerfile rather than any project-local Dockerfile.
docker build --platform "$DOCKER_PLATFORM" -f benzhi.Dockerfile -t "$IMAGE_NAME:latest" .

echo ""
echo "Docker image '$IMAGE_NAME' built successfully for '$DOCKER_PLATFORM'."
echo ""
echo "Next steps (for testing):"
echo "  docker run -it $IMAGE_NAME:latest"
