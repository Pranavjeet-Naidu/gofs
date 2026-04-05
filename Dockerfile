FROM ubuntu:22.04

ENV DEBIAN_FRONTEND=noninteractive

RUN sed -i 's|http://ports.ubuntu.com|http://in.ports.ubuntu.com|g' /etc/apt/sources.list && \
    apt-get update -o Acquire::Retries=3 && \
    apt-get install -y --no-install-recommends \
        fuse3 \
        libfuse3-dev \
        make \
        git \
        pkg-config \
        ca-certificates \
        curl && \
    rm -rf /var/lib/apt/lists/*
    
# Install newer Go manually (faster + controlled)
RUN curl -LO https://go.dev/dl/go1.22.5.linux-amd64.tar.gz && \
    tar -C /usr/local -xzf go1.22.5.linux-amd64.tar.gz && \
    rm go1.22.5.linux-amd64.tar.gz

ENV PATH="/usr/local/go/bin:${PATH}"

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN make build
