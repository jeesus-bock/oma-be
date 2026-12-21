# Backend image deployment pipeline

## Purpose

Keep the public backend image and the Vercel-hosted frontend/backend deployment in
sync when this repository changes. Deployments should happen in response to a
successful image publication; **there should be no scheduled deployments**.

This document records the current setup and agreed direction. The pipeline is
still a draft; the workflow needs to be merged to `main` and provided with its
required GitHub secrets before it can run end to end.

## Current setup

- This repository contains the Go backend and its Dockerfile.
- The image is published to Docker Hub as `jeesusbock/oma-be:latest`.
- The Vercel project is configured from the separate `oma-fe` repository.
- The Vercel project's Git connection should remain pointed at `oma-fe`, which
  contains the frontend and Vercel service configuration.
- `oma-fe/backend/Dockerfile.vercel` uses
  `FROM jeesusbock/oma-be:latest`.
- Vercel routes `/reverse/...` requests to its backend container service.
- A push to `oma-be` does **not** by itself tell Vercel to redeploy. GitHub
  Actions in `oma-be` detects that push and triggers the Vercel deployment
  after publishing the image.
- A draft workflow is tracked at
  [`.github/workflows/main.yaml`](./.github/workflows/main.yaml). It runs tests,
  publishes `latest` from `main`, then triggers Vercel. It requires the
  repository secrets described below before it can publish and deploy.

The relevant configuration is in [`Dockerfile`](./Dockerfile) in this
repository and [`vercel.json`](../oma-fe/vercel.json) and
[`backend/Dockerfile.vercel`](../oma-fe/backend/Dockerfile.vercel) in `oma-fe`.

## How the repositories connect

Vercel should be connected to GitHub through the `oma-fe` repository, not to
`oma-be` for this deployment. The frontend, `vercel.json`, and
`backend/Dockerfile.vercel` are in `oma-fe`; that is the source Vercel needs to
build the complete frontend/backend deployment.

GitHub Actions—not Vercel's Git integration—watches pushes to `oma-be`. After
the image is successfully published, the action calls a Vercel Deploy Hook.
That hook tells the Vercel project to rebuild the selected branch of `oma-fe`,
which then pulls `jeesusbock/oma-be:latest`.

Vercel Deploy Hooks are available on the Hobby plan (up to five per project).
They are built in and do not require installing a separate integration. A
Deploy Hook triggers a deployment of a selected branch of the Git repository
connected to the Vercel project; Vercel accepts GET or POST requests without
an authorization header. The unique URL itself is a secret.

```text
push to jeesus-bock/oma-be main
  -> GitHub Actions in oma-be runs Go tests
  -> build and push jeesusbock/oma-be:latest to Docker Hub
  -> after the push succeeds, POST to the oma-fe Vercel Deploy Hook once
  -> Vercel builds the selected oma-fe branch, including its backend service
```

Do not connect the Vercel project to `oma-be` expecting Vercel to monitor that
repository and redeploy the existing frontend project. The GitHub Actions
workflow in `oma-be` is responsible for detecting backend pushes and requesting
the redeployment of the `oma-fe` project.

## Workflow responsibilities

The draft workflow at [`.github/workflows/main.yaml`](./.github/workflows/main.yaml)
should:

1. Run on pushes to `main` when backend source or the Dockerfile changes, and
   support manual `workflow_dispatch` for recovery. The production publish and
   deployment steps must remain restricted to `main`.
2. Run `go test ./...`; stop if tests fail.
3. Build and push `jeesusbock/oma-be:latest` to Docker Hub; stop if publishing
   fails.
4. Only after the successful `latest` push, POST to the Deploy Hook URL for
   the Vercel project connected to `oma-fe`. Other image tags, if added later,
   must not trigger production deploys.
5. Report the hook response. The workflow does not need to wait for the Vercel
   deployment to finish; check its eventual result in Vercel separately.

Create the hook under the `oma-fe` project's **Settings → Git → Deploy Hooks**
and select its production branch. Configure these `oma-be` repository secrets
before enabling production publishing:

- `DOCKERHUB_USERNAME`: Docker Hub username.
- `DOCKERHUB_TOKEN`: Docker Hub access token with permission to push the image.
- `VERCEL_OMA_FE_DEPLOY_HOOK_URL`: full Deploy Hook URL for the `oma-fe`
  production branch.

Do not commit the hook URL, Docker Hub password, or access token. The workflow
does not wait for Vercel to finish its build; check the resulting deployment in
Vercel separately.

## Image tags and release traceability

The current Vercel Dockerfile consumes the mutable `latest` tag. The agreed
approach is to trigger deployment only after the new `latest` image is
available. Immutable image tags or digests are not required for now. If exact
source-to-deployment traceability becomes important later, revisit immutable
tagging and update the `oma-fe` Dockerfile to reference the selected tag or
digest; publishing an extra tag alone does not change what Vercel deploys.

## Operational notes

- A Deploy Hook starts a deployment; it is not a guarantee of build success.
  Verify the deployment status and logs in the Vercel project.
- Vercel builds the Git-connected `oma-fe` project and reads its configured
  branch. GitHub Actions in `oma-be` detects backend pushes and triggers the
  hook; Vercel does not need to watch `oma-be` for this pipeline.
- Deploy Hook URLs can trigger deployments for anyone who obtains them. Treat
  them like credentials and rotate the hook if it is exposed.
- Keep a manual redeployment path available in Vercel for recovery.

## Decisions recorded

The following decisions are recorded in [`personalnotes.md`](./personalnotes.md)
and reflected in the proposal:

- Use GitHub Actions for finer control.
- Only `main` publishes the production image.
- Only production image updates trigger deployment; currently that means
  updates to `latest`.
- Do not pin immutable image tags or digests for now.
- The workflow does not wait for Vercel to finish; check the deployment result
  separately.
- Use a Vercel Deploy Hook; the Hobby plan supports it without installing a
  separate integration.
- Keep the Vercel project's Git connection on `oma-fe`; GitHub Actions in
  `oma-be` detects its pushes and triggers the `oma-fe` deployment.

## References

- [Vercel Deploy Hooks](https://vercel.com/docs/deploy-hooks)
- [`oma-fe` Vercel configuration](../oma-fe/vercel.json)
- [`oma-fe` backend image reference](../oma-fe/backend/Dockerfile.vercel)
