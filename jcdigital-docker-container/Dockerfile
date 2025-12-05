FROM golang:1.22-alpine AS builder

WORKDIR /app

# install dependencies needed
RUN apk add --no-cache git ca-certificates postgresql-client

# copy go.mod and go.sum
COPY go.mod go.sum ./
RUN go mod download

# copy the entire project
COPY . .

# build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o jcdservice ./cmd/jcdservice

# ------------------------ #
# Final image
# ------------------------ #
FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache postgresql-client

# copy binary
COPY --from=builder /app/jcdservice /app/jcdservice

# copy wait script
COPY jcdigital-docker-container/wait-for-postgres.sh /wait-for-postgres.sh
RUN chmod +x /wait-for-postgres.sh

EXPOSE 8080

CMD ["/app/jcdservice"]
