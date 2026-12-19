# oma-be

Minimal Go HTTP backend with a single endpoint that reverses a given string.

The backend source is kept in a private repository and separate from the public `oma-fe` frontend repository. The frontend consumes this backend through the public Docker image `jeesusbock/oma-be:latest`, which keeps the backend implementation compartmentalized.

## Requirements

- Go 1.26.2 or newer (no external dependencies)

## Run

Start on the default port (`8081`):

```sh
go run .
```

Start on a custom port using the `PORT` environment variable:

```sh
PORT=9090 go run .
```

## Usage

```sh
curl http://localhost:8081/reverse/hello
# olleh
```

## Test

```sh
go test -v ./...
```

## Build and publish the Docker image

After adding or changing backend features, run the tests and build the Docker image:

```sh
go test -v ./...
docker build -t jeesusbock/oma-be:latest .
```

Log in to Docker Hub and publish the image:

```sh
docker login
docker push jeesusbock/oma-be:latest
```

Publishing a new image does not trigger a deployment of `oma-fe` on Vercel. Redeploy the frontend project on Vercel after the push so that Vercel pulls and uses the latest image.

From the `oma-fe` repository, production redeployment can be started with:

```sh
vercel --prod
```
