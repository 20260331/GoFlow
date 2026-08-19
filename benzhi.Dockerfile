# GoFlow evaluation image. Keep the Go toolchain available for in-container
# editing, compilation, tests, and examples.
FROM golang:1.22.12-bookworm

ENV GOTOOLCHAIN=local
ENV PATH=/usr/local/go/bin:/go/bin:${PATH}

WORKDIR /app

# GoFlow currently has no external module requirements, so there is no go.sum
# and no dependency download step is needed.
COPY go.mod ./

# Copy source after the module metadata so Docker can cache the toolchain layer.
COPY . .

# Verify that every Go package is buildable during image construction.
RUN go build ./...

CMD ["bash"]
