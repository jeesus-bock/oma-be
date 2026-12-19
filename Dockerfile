FROM golang:1.26.2-alpine
WORKDIR /user/src/app
RUN apk add --no-cache git
COPY . .
RUN go build -o main .
ENV PORT=8081
EXPOSE ${PORT}
CMD ["./main"]