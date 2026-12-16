# Custom public domains · pilot

StatusDrop can serve a workspace's existing public page at the root of a verified hostname. The feature is **off by default**. This version targets one process with one companion SQLite database. Keep the original StatusDrop address available. A change of domain does not copy or rewrite measurements, incidents, grants, subscribers or saved page designs.

## Offer quotes without activating Cloudflare

For KaiCorp, set only `STATUSDROP_DOMAIN_CONTACT=contact@kaicorplabs.com` in the workspace deployment. Leave the listener, grants, target and Cloudflare credentials unset. Other operators can supply their own inbox or leave the offer hidden. No extra database or SMTP setup is required.

Owners can preview a proposed subdomain, then prepare a localized message or copy it into webmail. The draft includes the permanent public link, or just the workspace ID if nothing is published. The owner sends it separately. There is no application-side order record, automatic charge, DNS check or provider registration. The quote stays in the email thread. Existing public and team links continue to work.

### First accepted quote

1. Confirm the workspace owner, desired subdomain and terms with the customer. Verify technical feasibility and pricing before promising a date. Wait for acceptance and operator approval before enabling paid infrastructure.
2. Follow the zone and isolated ingress checks below. Use test workspaces for the release checks.
3. Set `STATUSDROP_DOMAIN_GRANTS` to the approved workspace UUID and exact subdomain, joined with `=`. Keep the contact configured for everyone else. Restart with the dedicated listener configured. Only the approved owner sees the technical steps for that host. DNS proof remains mandatory.
4. Disconnect before changing or removing a grant. A removed grant blocks routing and access to the wizard. It does not cancel the provider registration. Restore the grant to complete removal if necessary.

## Before enabling a zone

Use a new, unused customer subdomain with a visible CNAME. Exclude apex domains, wildcards, private DNS suffixes and customer-side proxies in this pilot. The provider's CNAME target and fallback origin need to be proxied as described in the [Cloudflare setup guide](https://developers.cloudflare.com/cloudflare-for-platforms/cloudflare-for-saas/start/getting-started/). Customer-side DNS should expose the CNAME directly.

Check whether Cloudflare for SaaS is enabled, what the subscription includes and whether the zone already has a fallback origin used by another application. Enabling the product may require payment details. See [activation](https://developers.cloudflare.com/cloudflare-for-platforms/cloudflare-for-saas/start/enable/) and [plans](https://developers.cloudflare.com/cloudflare-for-platforms/cloudflare-for-saas/plans/).

For a read-only preflight, provide `STATUSDROP_CF_READ_TOKEN_FILE` with a path to a token with SSL and Certificates Read, and `STATUSDROP_CF_ZONE_ID`. Alternatively, provide `STATUSDROP_DOMAIN_ZONE` and Zone Read for the lookup. Run `python3 scripts/domain-preflight.py`. It performs GET requests only. A failed check means capacity or routing is unconfirmed. Review [quota scope and limits](https://developers.cloudflare.com/cloudflare-for-platforms/cloudflare-for-saas/quotas-and-billing/) and the [fallback origin API](https://developers.cloudflare.com/api/resources/custom_hostnames/subresources/fallback_origin/methods/get/). The operational soft limit may differ from the subscription allowance.

## Configuration

| Variable | Purpose |
| --- | --- |
| `STATUSDROP_DOMAIN_CONTACT` | Plain email address for quote requests. Optional. |
| `STATUSDROP_DOMAIN_GRANTS` | Comma-separated `workspace-uuid=status.customer.example` pairs. One exact subdomain per workspace. Empty by default. |
| `STATUSDROP_DOMAIN_LISTEN` | Dedicated loopback listener such as `127.0.0.1:3469`. Leaving it empty disables technical setup and provider activity. The quote option remains available if configured. |
| `STATUSDROP_DOMAIN_ZONE` | Provider zone, e.g. `example.com`. Reserved for the operator. |
| `STATUSDROP_DOMAIN_TARGET` | Stable, proxied CNAME target under this zone, e.g. `pages.example.com`. |
| `STATUSDROP_CF_ZONE_ID` | Identifier of the provider zone. |
| `STATUSDROP_CF_TOKEN_FILE` | Mounted file containing a token scoped to this zone with [SSL and Certificates Write](https://developers.cloudflare.com/api/resources/custom_hostnames/methods/create/). |

Requires workspaces and OIDC. Keep the token out of the web bundle and repository. The operator configures the zone and fallback separately. The application creates and removes custom hostnames only. Allow DNS and outbound HTTPS to the Cloudflare API, Cloudflare DNS-over-HTTPS and the configured public target.

Run the dedicated connector in the listener's network namespace, including when using containers. Preserve the original Host header. Keep unknown hosts on the existing shared tunnel rejected. The isolated listener exposes only the public reader, its assets, the current workspace's public data, feed, initial subscription request and a small routing check. Management, the team reader and confirmation tokens stay on the original site. Disable caching for dynamic HTML, API, RSS and probe responses at the edge. See [connection details](https://developers.cloudflare.com/cloudflare-for-platforms/cloudflare-for-saas/reference/connection-details/).

## Lifecycle

1. Open `/app?view=domain&space={uuid}` as the owner of a published page. The owner-only endpoint `/api/spaces/{uuid}/domain` accepts a GET and revision-checked POST actions `start`, `check` and `remove`. POST requires the usual same-origin JSON and `X-StatusDrop: 1` header.
2. Publish the generated TXT at `_statusdrop.<hostname>`. Verify it before creating a resource. Retain it for reconnection checks. Each space gets one slot. The single-writer pilot reserves at most ten slots. Each creation also requires a working fallback and usage below 100, the operational allocation and the enforcement threshold. Pending resources count toward usage. Other systems sharing the quota can change the bill independently. This policy assumes 100 included names.
3. Point the customer CNAME to the supplied target. StatusDrop checks the first DNS hop, Cloudflare's hostname and certificate states and a live HTTPS request to `/.well-known/statusdrop`. The probe connects to the configured target with the verified customer's TLS name and expects the correct page identity. HTTP certificate validation and renewal are managed by Cloudflare. See [certificate validation](https://developers.cloudflare.com/cloudflare-for-platforms/cloudflare-for-saas/security/certificate-management/issue-and-validate/validate-certificates/http/).
4. The worker resumes from SQLite, polls pending registrations, rechecks active names every five minutes and removes unactivated requests after 48 hours. A changed DNS destination suspends serving. After 30 minutes without a successful check an old binding stops serving. Publishing zero services also blocks the domain. Deleting the CNAME and disconnecting in the dashboard disables the mapping and schedules retries if provider deletion fails.
5. An interrupted create can leave the provider outcome uncertain. The dashboard asks for operator review. Check the zone's hostname inventory and reconcile the specific resource before retrying. The service never adopts or deletes an unknown remote registration based solely on its name.

## Release checks and rollback

Validate two test hostnames with distinct pages via the real isolated connector before admitting customers. Observe the quota before, during and after the test. Verify the expected public identity, rejection of unrelated hosts and private routes, RSS, successful signup and canonical management links. Check that a failed certificate, lost DNS and removal leave the original address working. A local simulation cannot verify the provider's edge, account capacity or certificate issuance.

To retire the pilot, coordinate removal of customer CNAMEs, disconnect each hostname, verify the provider inventory and quota, then disable the dedicated listener and connector. Keep the companion database and original routes. Disabling the listener alone leaves Cloudflare registrations allocated.
