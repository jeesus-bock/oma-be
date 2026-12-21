# Personal notes

## Deployment pipeline decisions

- Use GitHub Actions for finer control over image publishing and deployment triggers.
- Only `main` publishes the production image.
- Only production image updates should trigger deployment; for now, that means updates to the `latest` tag.
- Do not pin deployments to immutable image tags or digests for now.
- Workflows do not need to wait for the Vercel deployment to finish; check the Vercel result separately.
- Use a Vercel Deploy Hook; it is available on the Hobby plan and does not require installing a separate integration.
- Keep the Vercel project connected to `oma-fe`; GitHub Actions in `oma-be` watches backend pushes and triggers that project's Deploy Hook.
