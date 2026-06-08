FROM golang:1.26-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /go-slo-lab .

FROM alpine:3.22
COPY --from=build /go-slo-lab /go-slo-lab
EXPOSE 8080
ENTRYPOINT ["/go-slo-lab"]
