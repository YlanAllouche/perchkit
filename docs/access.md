# Visitor access and invitation links

New apps default to public for operators unless overridden. Delegated creators default to `me`. A hard-to-guess path on a public site can still be opened by anyone. Select link access before publishing material meant for invitees. These settings control visitors. [Operator permissions](dashboard.md) are separate.

## Choose an audience

| Access | Who can open the app | Route |
| --- | --- | --- |
| public | Anyone on the internet | /name/ |
| link | Anyone with a valid invitation | /name/ with Funnel or /s/name/ on CloudFront |
| me | Configured owner identities | Private /name/ |
| team | Approved identities plus owners | Private /name/ |
| tailnet | Peers with node access | Private /name/ |
| tailnet-link | Allowed peers with a grant | Private /name/ |
| mixed | Anyone, with optional Tailscale identity or invitation | Node /name/ via Funnel or direct Tailscale |

Mixed access exposes the page to everyone. An app's Lambda decides which actions require a verified organizer or invitation. See the [examples](examples.md) and [gateway setup](setup.md).

Use `--access` at deployment, or `perchkit access NAME --access MODE` afterward. Use `--allow alice@example.org,bob@example.org` for team access. The optional private host supports `--host NODE` when mapped to that app. Existing apps retain their current audience when updated. A conflicting manifest requires an explicit override. There is no public directory.

## Storage on a shared hostname

A data-enabled Lambda has AWS permissions for its own DynamoDB partition. A browser treats paths on the same HTTPS hostname as one origin. For example, code on `/blog/` can call `/birthday/api/attendance` as the visitor. If that visitor is an organizer, the response can include the guest list.

Perchkit shows a warning in the app overview and CLI results when an app uses a per-app data role and a shared path. This leaves the audience and deployment unchanged. A dedicated hostname separates browser origins. Use one for sensitive records. Operator dry runs can identify data roles from a local profile. Connected dry runs stay offline and cannot see the gateway’s role configuration.

## What expires?

- App data and answers persist by default. An access deadline stops visits without deleting answers.
- CLI invitations have no expiry and allow unlimited redemptions unless you pass `--expires` or `--max-uses`. The optional JavaScript invitation helper defaults to seven days.
- Opening the invitation page costs no use. Selecting **Open invitation** starts a session for up to 12 hours and counts as one use. Revocation and earlier expiry still apply.
- Response limits are independent. In the RSVP example, **Check again** reads the existing answer after a failed request. A second answer cannot overwrite the first.

## Short links

Invitations use `/name/i#<secret>` with a 22-character random fragment. The grant ID used by the app, audit trail and revocation stays out of the link. Opening the page removes the fragment from browser history. Only the explicit confirmation sends the secret to the gateway. Keep the full link private.

Reserve `i` at the app root for invitations.

## A personalized invitation

```sh
perchkit deploy examples/rsvp
perchkit share rsvp --label "Guest 1" --recipient guest-1 --expires 7d
perchkit shares rsvp
perchkit revoke rsvp --id GRANT_ID
```

[RSVP](../examples/rsvp) needs an application data role as described in [setup](setup.md). Use an opaque recipient reference. A link proves possession of an invitation. Anyone who receives a forwarded copy can use it. Link previews never consume a use. An explicit redemption opens an HTTPS session for up to 12 hours, subject to earlier expiry or revocation. Use `--max-uses 1` for a single session. The RSVP app independently enforces one answer per grant. A guest may reopen a multi-use link to see their original answer.

The [server-side invitation helper](../internal/store/invitations.mjs) can create and revoke grants from a trusted, data-enabled app backend. Protect issuance with your own administrator authorization. Keep the destination URL in trusted configuration. Never expose an unrestricted minting endpoint.

## What your app owns

Perchkit supplies the invitation ID, optional guest name and optional recipient reference to the authorized backend. Your app decides what that visitor may do. For example, the [RSVP handler](../examples/rsvp/api/rsvp.ts) accepts an answer and its [storage adapter](../examples/rsvp/api/index.ts) writes once per grant using a DynamoDB condition. Two links issued to the same recipient have different grant IDs. If your rule is one answer per verified person, add identity verification and enforce that rule in your app.

| Redeem a link | Answer in the example | Revisit after answering |
| --- | --- | --- |
| ![Open invitation](images/invite.png) | ![Garden supper question](images/rsvp.png) | ![Saved answer](images/confirmed.png) |

Use `--display-name Alex` for a guest-visible greeting. The private `--label` is for management. Anyone with the link can see the guest name if the app displays it.

Track the grant ID alongside a private guest list. Inspect consumption in **Shares** and check the answer in the app's own data. A redeemed invitation does not mean a guest answered yes. Keep the link secret, avoid putting real names in labels and revoke lost links individually.
