FROM golang:1.22
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /notifier
ENV DATA_DIR=/data
VOLUME ["/data"]
ENTRYPOINT ["/notifier"]
