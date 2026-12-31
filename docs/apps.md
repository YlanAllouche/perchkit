# Build and operate an app

## Build an app

```json
{
  "name": "notes",
  "output": "dist",
  "api": "api/index.ts",
  "build": ["npm", "run", "build"]
}
```

All fields in `perchkit.json` are optional. The CLI detects dist, build, public or the project root with an index.html. It also detects api/index.ts, api/index.js and api/index.mjs. Build commands run locally, including on dry runs unless you pass `--no-build`. Use a dedicated output directory. Allowed file types include JSON, PDFs and text files, so the filter alone cannot identify private content.

Export a Node.js Lambda `handler` returning an API Gateway v2 response. The gateway forwards a restricted set of headers and supplies `event.requestContext.authorizer.lambda` with slug, actor, shareId and recipient when available. It removes the deployment prefix from `event.rawPath`. A browser call to `./api/time` reaches the app as `/api/time`. App functions receive PERCHKIT_TABLE and PERCHKIT_SLUG. Data-enabled roles can access only their own app data and grants.

## Operations

```sh
perchkit list
perchkit status notes
perchkit releases notes
perchkit rollback notes --version VERSION
perchkit activity notes --since 7d
perchkit audit notes
perchkit stats --since 1d
perchkit costs
perchkit logs notes --since 1h
perchkit expire notes --expires 24h
perchkit remove notes
```

Gateway-served routes can expire. Direct public CloudFront files cannot. Removal revokes grants and retires routes, retaining release objects, app functions and data. Rollback preserves the current audience and app data. On the AWS-only route, a public CloudFront update copies files into the public prefix with the entry point last. During the copy, visitors can see files from two releases. Retiring a URL cannot recall downloaded copies.

## Limits

- The local bundle limit is 5,000 files and 256 MiB. The private management API accepts up to 32 MiB including archive headers. Gateway-served assets have a 4 MiB per-file limit. Use direct public S3 routes for larger public files.
- A shared hostname is appropriate for mutually trusted apps only. Use separate distributions and accounts for unrelated publishers. Direct AWS operators can manage all apps. [Delegated creators](management.md) manage their own apps and must be trusted to share a browser origin.
- Private and Funnel hosting require an online Tailscale gateway. CloudFront hosting has no always-on VM dependency. Custom public domains are on the [roadmap](../ROADMAP.md).

See [who can visit](access.md), [release storage](s3.md) and [the dashboard](dashboard.md).
