FROM node:24-bookworm-slim AS web
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.25.7-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -trimpath -o /out/free-lot ./cmd/free-lot

FROM debian:bookworm-slim
RUN apt-get update && apt-get install --no-install-recommends -y ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/free-lot /usr/local/bin/free-lot
COPY --from=web /src/dist /usr/local/share/free-lot/web
ENV FREE_LOT_WEB_DIR=/usr/local/share/free-lot/web
USER 65532:65532
ENTRYPOINT ["free-lot"]
