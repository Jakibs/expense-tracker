FROM golang:1.22-alpine AS build

WORKDIR /app


COPY go.mod go.sum ./
RUN go mod download


COPY . .

WORKDIR /app/cmd/api
RUN go build -o /bin/expense-api


FROM alpine:3.18
RUN apk add --no-cache ca-certificates

COPY --from=build /bin/expense-api /bin/expense-api

ENV APP_PORT=8080
EXPOSE 8080

ENTRYPOINT ["/bin/expense-api"]
