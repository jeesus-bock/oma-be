# oma-be

Minimal Go HTTP backend with a single endpoint that reverses a given string.

## GitHub Actions pipeline

The [GitHub Actions workflow](./.github/workflows/main.yaml) tests changes to
`main`, builds and publishes `jeesusbock/oma-be:latest` to Docker Hub, then
calls the Vercel Deploy Hook to redeploy `oma-fe`. It runs on relevant pushes
to `main` or a manual request; there are no scheduled deployments.

### Why it is structured this way

I deliberately kept `oma-fe` and `oma-be` in separate repositories instead
of using a monorepo because I am not too familiar with monorepos.

The application is deployed as the combined `oma-fe` project. This workflow
publishes the backend Docker image to Docker Hub, then calls the Vercel Deploy
Hook for `oma-fe` (stored as the `VERCEL_WEBHOOK_URL` GitHub Actions secret in
`oma-be`) so Vercel picks up the new image.

This lets backend updates deploy without a companion push to `oma-fe`.


### Limitations and possible improvements

As the app is rudimentary and the pipelines amateurish, there is bound to be
room for improvement.

- `latest` is mutable, so a deployment is not pinned to the exact backend
  source revision. Immutable tags or image digests could improve traceability.
- Frontend pushes deploy through Vercel's Git integration, while backend image
  updates trigger the Deploy Hook. Close-together changes can therefore cause
  two deployments. Coordinating or debouncing them could reduce duplicate
  builds, at the cost of more workflow complexity or deployment delay.
- The workflow verifies that Vercel accepts the hook request, not that the
  deployment finishes successfully. A future health check or deployment-status
  check could verify the live result.
- The Docker Hub image is public, so its contents should be treated as public.

### Required GitHub Actions secrets

Configure these secrets in the `oma-be` repository settings:

- `DOCKERHUB_USERNAME`: Docker Hub username.
- `DOCKERHUB_TOKEN`: Docker Hub access token with permission to push the image.
- `VERCEL_WEBHOOK_URL`: Deploy Hook URL for the `oma-fe` production branch.

To run the workflow manually, use **Actions → Publish backend image → Run
workflow** on the `main` branch.

## Requirements

- Go 1.26.2 or newer (no external dependencies)

## Run locally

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
