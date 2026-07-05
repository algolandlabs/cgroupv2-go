FROM ubuntu:24.04

ARG TARGETARCH

RUN apt-get update && apt-get install -y \
    wget \
    ca-certificates \
    gcc \
    build-essential \
    libseccomp-dev \
    pkg-config \
    curl \
    tar \
    gzip \
    sudo \
    && rm -rf /var/lib/apt/lists/*

RUN wget https://go.dev/dl/go1.26.0.linux-${TARGETARCH}.tar.gz && \
    tar -C /usr/local -xzf go1.26.0.linux-${TARGETARCH}.tar.gz && \
    rm go1.26.0.linux-${TARGETARCH}.tar.gz

ENV PATH="/usr/local/go/bin:${PATH}"

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

CMD ["go", "test", "-v", "./..."]
