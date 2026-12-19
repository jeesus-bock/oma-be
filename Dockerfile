FROM golang:1.26.2-alpine AS builder
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /oma-be .

FROM scratch
COPY --from=builder /oma-be /oma-be
ENV PORT=8081
EXPOSE 8081
ENTRYPOINT ["/oma-be"]