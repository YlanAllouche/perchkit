# Operator setup

Use a dedicated AWS environment and a named deployment profile. Keep the Terraform root, generated state, credentials, TLS keys and local profile outside this repository. The module uses fixed names and supports one installation per account and region combination, with globally named CloudFront functions per account.

## Build and provision

Install Go 1.27.5, Node 24 or newer, npm, make, zip, Terraform 1.10 or newer, AWS CLI v2 and jq. On Linux, run the following from a checkout.

```sh
make install gateway
make test
```

Add ~/.local/bin to PATH. The installer places a CLI and the Codex skill in your home directory. It also builds bin/gateway.zip. Use a private Terraform directory alongside this checkout. A minimal root looks like this.

```hcl
provider "aws" {
  region = "ca-central-1"
}

module "perchkit" {
  source = "../perchkit/infra/terraform"
  gateway_zip = "../perchkit/bin/gateway.zip"
  apps_with_data = ["rsvp"]
}

output "profile" {
  value = merge(module.perchkit.profile, { awsProfile = "perchkit" })
}

resource "aws_iam_role_policy" "operator" {
  role   = "perchkit-operator"
  policy = module.perchkit.operator_policy
}
```

Create an operator IAM role with a trust policy for your own federation provider and configure the corresponding temporary-credential AWS profile first. Provision with an authorized infrastructure identity. Keep remote state encrypted and access-controlled, or restrict local state and backups to the operator. The state includes the HTTP origin secret. Use Terraform init, review the plan and apply the changes. CloudFront propagation takes several minutes. No public domain purchase is required.

```sh
umask 077
terraform output -json profile > profile.json
perchkit init --config-file profile.json
perchkit doctor
```

The profile goes under the OS user configuration directory, or a file specified by PERCHKIT_CONFIG. Add other app names to apps_with_data before first deploying data-enabled backends. Other functions have logging permissions only. Configure an AWS budget, app function log retention and storage cleanup based on usage. The infrastructure module creates billable resources. Account budgets send alerts and do not enforce a cap.

Set budgetName in the profile and grant budgets:ViewBudget for that budget ARN to use `perchkit costs`. Amounts reflect the configured AWS budget and may include other workloads. A null forecast means AWS has no forecast yet.

The direct S3 path uses CloudFront origin access control. HTTP API Gateway has a public endpoint and requires a distribution-supplied header checked by the gateway before dispatch. Direct requests may incur metered gateway charges even when rejected. There is no caching on protected routes.

## Optional tailnet gateway

Build with `make tailnet`. Run one process per hostname on a persistent host with Tailscale HTTPS enabled. Each process embeds its own `tsnet` node. Give each one a unique, persistent, private state directory and a separate enrollment key. Scope tailnet access to the intended clients. The hostnames `private`, `admin` and `apps` are examples. Choose your own names and keep the real tailnet suffix in your private deployment profiles. These settings start one shared private app node.

```sh
export PERCHKIT_MODE=private
export PERCHKIT_NODE=private
export PERCHKIT_OWNERS=alice@example.org
export TS_STATE_DIR="$HOME/.local/state/perchkit/$PERCHKIT_NODE"
export AWS_REGION=ca-central-1
export AWS_PROFILE=perchkit
export TABLE_NAME=perchkit
export BUCKET_NAME="$(jq -r .bucket profile.json)"
./bin/perchkit-tailnet
```

Supply a single-use tagged `TS_AUTHKEY` from a secret store for enrollment and remove it after login. Use the gateway policy for serving apps. Add `tailnetUrl` to the deployment profile, for example `https://private.example.ts.net`. Use a stable node ID for a tagged owner. Set `PERCHKIT_SUBJECT_KEY_FILE` as described below to send app-scoped account IDs and [backend permissions](examples.md#authorize-actions-in-your-backend) to private APIs. For both private and Funnel nodes, apply the updated `private_gateway_policy` before deploying the gateway. It includes a projected `GetItem` for creator grants. The public gateway Lambda and app roles do not need that permission. Names may appear in certificate transparency logs.

For a dedicated private origin, run a separate private node with `PERCHKIT_NODE=finance` and `PERCHKIT_MOUNT=ledger`, then deploy `ledger` with `--host finance`. Without a mount, private apps share the node by path. Keep the management profile and Funnel disabled on both types of private app node. Check that the node received its intended DNS name. A suffixed name causes startup to fail.

## Verification and upkeep

Run `python3 scripts/check-invitation.py` only against a test deployment of the bundled RSVP app. It creates a synthetic answer, exercises replay protection and revokes its test grant. Check for a denial on the direct application origin and an unauthenticated link request. Keep signed links and browser session fragments private.

Set static_activity to false in Terraform to omit public HTML analytics. For dynamic activity set PERCHKIT_ANALYTICS=off in the gateway environment. Reinstall the profile after infrastructure output changes. Records expire using DynamoDB TTL after 30 days for requests and 365 days for audit events. Expiry checks happen on access. CloudFront logs may be delayed or omitted. No application telemetry is sent to the project maintainers.

To decommission, disable publication and stop private hosts. Inventory Lambda versions and release prefixes, export any required data, then explicitly remove retained functions, log groups and bucket contents when ready. Review a Terraform destroy plan before deleting the platform. Remove operator trust, node access and local credentials separately.

## Host the private management API and dashboard

Build the dashboard before compiling the gateway so the static UI is embedded. For an ARM64 Linux instance run the following from a release checkout.

```sh
make dashboard
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o bin/perchkit-tailnet ./cmd/tailnet
```

Use a separate process with `PERCHKIT_MODE=management`, `PERCHKIT_NODE=admin` and a fresh `TS_STATE_DIR`. Set `PERCHKIT_MANAGEMENT_PROFILE` to an absolute path to a private operator JSON profile and `PERCHKIT_ADMINS` to a comma-separated list of numeric Tailscale user IDs. For EC2 use the Terraform profile output without a workstation's `awsProfile`. Attach a dedicated instance role with the operator policy and, if configured, budget read access. Require IMDSv2. The visitor-only policy cannot publish. Never attach the operator role to application Lambdas. Run the gateway under its own OS user, keep its state directory on encrypted persistent storage, and enable automatic restart.

Allow intended users to reach this private node on TCP 443. Open `https://admin.example.ts.net/` using your own tailnet suffix or follow the [management guide](management.md). The CLI and hosted dashboard use the same private API. The listener checks the destination, looks up the actual source with WhoIs and requires an untagged personal device for management. Keep the management API off public proxies. Builds run on the creator's machine. Shared app origins require mutual trust.

### Optional public and private visitors at one address

Run a separate process with `PERCHKIT_MODE=funnel`, `PERCHKIT_NODE=apps`, its own `TS_STATE_DIR`, the app table and bucket settings and no management profile. Use this only for applications intended to be reachable from the internet. Permit Funnel for the selected gateway node in your Tailscale policy. Set `mixedUrl` in the deployment profiles to its HTTPS node origin, without a path or port. Create a private key once, keep it outside the repository, and back it up with the node state. Replacing it changes the app-scoped visitor identifiers.

```sh
umask 077
test -e "$TS_STATE_DIR/subject.key" || openssl rand -out "$TS_STATE_DIR/subject.key" 32
export PERCHKIT_SUBJECT_KEY_FILE="$TS_STATE_DIR/subject.key"
export PERCHKIT_FUNNEL=on
export PERCHKIT_ORGANIZERS='{"blog":["12345"],"birthday":["12345"]}'
```

Restart the gateway. With `mixedUrl` configured, public, invitation-only and mixed apps use the node’s HTTPS port 443 at `/name/`. Only mixed apps receive a Tailscale subject. Deploy the updated AWS gateway Lambda and Tailscale gateway before upgrading the CLI. To move an existing CloudFront app, reapply its audience with `perchkit access NAME --access public` or `--access link`. Check that files fit the 4 MiB gateway limit first. This retires the old route. Redistribute invitation links using the new base address and original fragment, or issue fresh grants. Without `mixedUrl`, public and invitation apps continue to use CloudFront. The listener for internet visitors accepts Funnel connections only. A separate listener accepts direct tailnet peers and resolves them with WhoIs. Both use the same URL. Use verified numeric IDs in the optional organizer map. App owners also have organizer access on direct personal connections. Verify the anonymous path from outside the tailnet and check authorization on the actual API, including a rejected write. Keep management on its separate private node.

### Let creators organize one mixed app

To give every enabled account with a creator grant the organizer role in one app, add `"creators"` to that app’s `PERCHKIT_ORGANIZERS` list on its Funnel node. Preserve existing entries when editing the map. For example, use `{"dinner":["creators"],"blog":["12345"]}` and restart that node. Use only numeric IDs when the organizer list should stay fixed.

This includes future creators. They must connect directly from a personal Tailscale device. The gateway checks the current creator grant on viewer and API requests. It needs DynamoDB `GetItem` access to the `MANAGEMENT_USERS` partition on this node. App Lambdas receive independent owner and creator flags as well as the organizer role. The owner and explicitly named organizers retain their independent access. A creator grant alone gives no management rights over someone else’s app.

### Add a second Funnel hostname

To keep event apps separate from a blog, enroll another node using the Funnel settings above. Give it a different name such as `events`, distinct persistent node state, and its own Funnel permission. Use the same app registry and subject key to preserve visitor IDs across moves. Configure the required organizers on the destination. Keep each node’s own Tailscale state private.

Add the following fields to the management and operator profiles, with your tailnet suffix. Restart the management process after updating its profile.

```json
{
  "mixedUrl": "https://apps.example.ts.net",
  "funnelHosts": ["events"]
}
```

An administrator can now choose the existing node for a new app or move a route. For example, move a mixed app with the following command.

```sh
perchkit access dinner --access mixed --host events
```

The route is now `https://events.example.ts.net/dinner/`. Check that the original path on `apps` returns 404 and that the intended audience can reach the new URL. Use `--host apps` to select the default node again. Existing grants survive a move. Revoke unwanted grants and distribute fresh links privately. An update within the Funnel audiences keeps the current hostname unless you select another one.

Each Funnel node can serve several apps. Reserve one node per group of mutually trusted apps. A separate hostname changes the [browser origin](architecture.md#security-boundaries). On one EC2 instance the processes can still share the same AWS role. Keep publisher access restricted.

One host is a single failure point for all Funnel apps, management and tailnet routes. Apps still on CloudFront continue independently. When moving a node, stop the old instance before restoring its state. Verify DNS, HTTPS and both audiences. Do not run two machines on a copy of the same node state.
