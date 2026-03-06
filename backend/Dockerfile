FROM golang:1.24-alpine
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /bin/server ./cmd/server
EXPOSE 8080
CMD ["/bin/server"]
