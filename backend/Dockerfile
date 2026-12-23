FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -mod=mod -trimpath -ldflags="-s -w" -o /out/users-api .

FROM alpine:3.22
RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/users-api /usr/local/bin/users-api
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/users-api"]
