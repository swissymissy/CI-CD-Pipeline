# build stage
FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o server

# final image
FROM alpine:latest

WORKDIR /app 

# grab only the already compile binary file of the server to this image
COPY --from=builder /app/server .

COPY --from=builder /app/index.html .

EXPOSE 8080
ENV PORT=8080
CMD [ "./server" ]