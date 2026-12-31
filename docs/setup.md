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

Build with `make tailnet`. Choose a persistent host, enable Tailscale HTTPS, define a Tailscale Service for TCP 443 and authorize the tagged service host. Scope grant policies to intended clients. Set these variables on the host using a private environment file or equivalent.

```sh
export PERCHKIT_SERVICES=perch,finance=ledger
export PERCHKIT_OWNERS=alice@example.org
export TS_STATE_DIR="$HOME/.local/state/perchkit"
export AWS_REGION=ca-central-1
export AWS_PROFILE=perchkit
export TABLE_NAME=perchkit
export BUCKET_NAME="$(jq -r .bucket profile.json)"
./bin/perchkit-tailnet
```

Supply a single-use tagged TS_AUTHKEY from a secret store for enrollment. Protect and persist TS_STATE_DIR. Remove the auth key after the first login. Use a narrowly scoped gateway identity with the permissions in the gateway policy when deploying a separate host. Add tailnetUrl to the local JSON profile, for example https://perch.example-tailnet.ts.net. Map tagged owners by stable node ID. A service's name can appear in certificate transparency logs. Hosts are not provisioned by the CLI.

## Verification and upkeep

Run `python3 scripts/check-invitation.py` only against a test deployment of the bundled RSVP app. It creates a synthetic answer, exercises replay protection and revokes its test grant. Check for a denial on the direct application origin and an unauthenticated link request. Keep signed links and browser session fragments private.

Set static_activity to false in Terraform to omit public HTML analytics. For dynamic activity set PERCHKIT_ANALYTICS=off in the gateway environment. Reinstall the profile after infrastructure output changes. Records expire using DynamoDB TTL after 30 days for requests and 365 days for audit events. Expiry checks happen on access. CloudFront logs may be delayed or omitted. No application telemetry is sent to the project maintainers.

To decommission, disable publication and stop private hosts. Inventory Lambda versions and release prefixes, export any required data, then explicitly remove retained functions, log groups and bucket contents when ready. Review a Terraform destroy plan before deleting the platform. Remove operator trust, service host approval and local credentials separately.

## Host the private management API and dashboard

Build the dashboard before compiling the gateway so the static UI is embedded. For an ARM64 Linux instance run the following from a release checkout.

```sh
make dashboard
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o bin/perchkit-tailnet ./cmd/tailnet
```

Start with the private gateway settings above. Set `PERCHKIT_NODE` to the desired node name, `PERCHKIT_MANAGEMENT_PROFILE` to an absolute path to a private operator JSON profile and `PERCHKIT_ADMINS` to a comma-separated list of numeric Tailscale user IDs. For EC2 use the Terraform profile output without a workstation's `awsProfile`. Attach a dedicated instance role with the operator policy and, if configured, budget read access. Require IMDSv2. The visitor-only policy cannot publish. Never attach the operator role to application Lambdas. Run the gateway under its own OS user, keep its state directory on encrypted persistent storage, and enable automatic restart.

Define a separate Tailscale Service for TCP 443 named `perch-admin` or set `PERCHKIT_MANAGEMENT_SERVICE` to a distinct service name. Keep this name out of `PERCHKIT_SERVICES`. Approve the gateway advertisement and allow intended users to reach this Service. Open `https://perch-admin.example.ts.net/` using your own tailnet suffix or follow the [management guide](management.md). The CLI and hosted dashboard use the same private API. The listener checks the destination, looks up the actual source with WhoIs and requires an untagged personal device for management. Keep the management API off public proxies. Builds run on the creator's machine. Shared app origins require mutual trust.

### Optional public and private visitors at one address

Use this only for applications intended to be reachable from the internet. Permit Funnel for the selected gateway node in your Tailscale policy. Set `mixedUrl` in the deployment profiles to its HTTPS node origin, without a path or port. Create a private key once, keep it outside the repository, and back it up with the node state. Replacing it changes the app-scoped visitor identifiers.

```sh
umask 077
test -e "$TS_STATE_DIR/subject.key" || openssl rand -out "$TS_STATE_DIR/subject.key" 32
export PERCHKIT_SUBJECT_KEY_FILE="$TS_STATE_DIR/subject.key"
export PERCHKIT_FUNNEL=on
export PERCHKIT_ORGANIZERS='{"blog":["12345"],"birthday":["12345"]}'
```

Restart the gateway. With `mixedUrl` configured, public, invitation-only and mixed apps use the node’s HTTPS port 443 at `/name/`. Only mixed apps receive a Tailscale subject. Deploy the updated AWS gateway Lambda and Tailscale gateway before upgrading the CLI. To move an existing CloudFront app, reapply its audience with `perchkit access NAME --access public` or `--access link`. Check that files fit the 4 MiB gateway limit first. This retires the old route. Redistribute invitation links using the new base address and original fragment, or issue fresh grants. Without `mixedUrl`, public and invitation apps continue to use CloudFront. The listener for internet visitors accepts Funnel connections only. A separate listener accepts direct tailnet peers and resolves them with WhoIs. Both use the same URL. Use verified numeric IDs in the optional organizer map. App owners also have organizer access on direct personal connections. Verify the anonymous path from outside the tailnet and check authorization on the actual API, including a rejected write. Keep management on its separate private Service.

One host is a single failure point for all Funnel apps, management and tailnet routes. Apps still on CloudFront continue independently. To migrate a host, enroll a new tagged instance, approve its existing Service advertisements, verify the new host and both audiences, then retire the old gateway. Do not run two machines on a copy of the same node state.
