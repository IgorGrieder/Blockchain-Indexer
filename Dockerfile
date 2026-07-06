FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN go build -o /bin/server ./cmd/server && go build -o /bin/worker ./cmd/worker
FROM alpine:3.20
COPY --from=build /bin/server /bin/server
COPY --from=build /bin/worker /bin/worker
CMD ["/bin/server"]
