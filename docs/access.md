# Visitor access and invitation links

New apps are public by default unless your profile overrides it. A hard-to-guess path on a public site can still be opened by anyone. Select link access before publishing material meant for invitees. These settings control visitors. [Operator permissions](dashboard.md) are separate.

## Choose an audience

| Access | Who can open the app | Route |
| --- | --- | --- |
| public | Anyone on the internet | /name/ |
| link | Anyone with a valid invitation | /s/name/ |
| me | Configured owner identities | Private /name/ |
| team | Approved identities plus owners | Private /name/ |
| tailnet | Peers with service access | Private /name/ |
| tailnet-link | Allowed peers with a grant | Private /name/ |

Use `--access` at deployment, or `perchkit access NAME --access MODE` afterward. Use `--allow alice@example.org,bob@example.org` for team access. The optional private host supports `--host SERVICE` when mapped to that app. Existing apps retain their current audience when updated. A conflicting manifest requires an explicit override. There is no public directory.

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

Perchkit supplies the invitation ID and optional recipient reference to the authorized backend. Your app decides what that visitor may do. For example, the [RSVP handler](../examples/rsvp/api/rsvp.ts) accepts an answer and its [storage adapter](../examples/rsvp/api/index.ts) writes once per grant using a DynamoDB condition. Two links issued to the same recipient have different grant IDs. If your rule is one answer per verified person, add identity verification and enforce that rule in your app.

| Redeem a link | Answer in the example | Revisit after answering |
| --- | --- | --- |
| ![Open invitation](images/invite.png) | ![Garden supper question](images/rsvp.png) | ![Saved answer](images/confirmed.png) |

Track the grant ID alongside a private guest list. Inspect consumption in **Shares** and check the answer in the app's own data. A redeemed invitation does not mean a guest answered yes. Keep the link secret, avoid putting real names in labels and revoke lost links individually.
