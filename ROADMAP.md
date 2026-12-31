# Roadmap

## Next

- Support arbitrary app-defined fields on individual shares, such as party size, language or seating group. Let the app read them through the verified invitation context. Keep private management notes separate and require the app to choose which fields guests can see.
- Provision additional tsnet nodes through the private management API. Administrators can already select preconfigured Funnel nodes by hostname.
- Discover app artwork at publish time. Prefer a Perchkit icon, then a bundled favicon, then an initial. Offer optional style guidance and keep artwork under the author’s control.
- Separate publishing credentials from visitor gateways. Give serving nodes only read and dispatch permissions. Recheck ownership in a private deployment service and limit each publish to the authorized app.
- Describe the private API with OpenAPI and evaluate MCP and WebMCP integrations.

## Later

- Explore separate hosts for workloads that need stronger isolation. Keep a single private management endpoint for the CLI and dashboard, with a registry mapping apps to hosts.
- Explore invitations restricted to a specific verified account. Today a forwarded link can be used by anyone who meets the app’s access requirements.
- Explore single sign-on (SSO) and isolated origins for independent publishers.
- Support custom public domains with DNS validation, managed TLS and rollback.
- Explore user file uploads backed by S3 and SQLite storage options. S3 already stores [deployment artifacts](docs/s3.md).
- Improve cost estimates, usage reports and alerts for retained data.
