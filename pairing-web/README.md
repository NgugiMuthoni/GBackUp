# GBackUp pairing website

This directory is a dependency-free static site for Cloudflare Pages. It routes direct `/pair/{id}` and `/recover/{id}` requests to `index.html`, validates URL structure, and displays only a small allowlisted status from a future public resolver API. It never authenticates, claims, approves, or transfers media. The website does not receive photos or videos.

## Current integration status

The Go service currently has **no public invitation/recovery resolver endpoints and no CORS middleware**. Existing invitation creation is authenticated `POST /v1/invitations`; invitation claims use signed `POST /v1/pairings/claim`. Recovery-link creation returns a one-time token from an authenticated endpoint, and recovery submission requires an authenticated registered device plus Phone B approval. There is no public recovery ID or link URL in the Go API.

For that reason, `config.js` leaves `apiBaseUrl` empty, and link status displays unavailable until the missing safe resolver API is implemented and deployed. Do not point the site at `/v1/pairings/claim` or expose recovery tokens to make the page appear functional.

### Resolver API contract needed

Before configuring `apiBaseUrl`, implement and test public, read-only endpoints in the Go service:

- `GET /v1/public/invitations/{id}` returns only `{ "status": "valid" }` or `{ "status": "revoked" }`; unknown IDs return `404`. It must not disclose owner IDs, device names, pairing details, credentials, or media metadata.
- `GET /v1/public/recoveries/{id}` returns only `{ "status": "valid" }` while unexpired and unused, `410` when expired, and `404` for unknown/revoked/used IDs. The URL ID must be distinct from the current bearer recovery token; link possession must not submit or approve a recovery.
- Both endpoints need strict per-origin CORS for the deployed Pages origin, `GET`/`OPTIONS` only, no credential cookies, request rate limiting, and generic errors. The current service has no CORS support.
- Recovery-link creation must return a public opaque `id` separately from any secret token used by authenticated, device-signed recovery submission. The current API only returns a token, so recovery-page resolution cannot be wired safely yet.
- Keep all decisions in the existing Go state machine. A valid status response is informational only; pairing claims still require signed device requests and recovery still requires explicit approval from B.

The page reads only the response `status` value. Unknown values, invalid JSON, redirects, authorization errors, and network failures render as unavailable; raw service responses are never inserted into the page.

## Configuration

Edit `config.js` at deployment time:

```js
window.GBACKUP_PAIRING_CONFIG = Object.freeze({
  apiBaseUrl: "https://YOUR_GO_BACKEND_HOST",
  resolverPaths: Object.freeze({
    invitation: "/v1/public/invitations/{id}",
    recovery: "/v1/public/recoveries/{id}",
  }),
});
```

`apiBaseUrl` is public browser configuration, not a secret. Use the same HTTPS API origin that the backend CORS allowlist permits. Local `http://localhost` is allowed for development; non-local HTTP is rejected. Do not put keys, recovery tokens, passwords, or credentials in this file or any URL.

### Environment variables

The static site currently has no runtime or build environment variables. Cloudflare Pages does not inject secret bindings into browser JavaScript; configure the public API origin in `config.js`. Do not add credentials or private keys as Pages variables for this site.

## Cloudflare Pages deployment

No Worker is needed for static hosting. Do not proxy or store media through Pages. The `_redirects` file provides direct-path rewrites, `_headers` adds browser security headers, and `404.html` supplies a fallback page.

The route rewrites target `/`, not `/index.html`. Pages normalizes the latter to `/`; under the `/pair/*` and `/recover/*` wildcard rules that normalization re-matches the source and is rejected as an infinite loop (error 100324).

### Git-connected deployment

1. In Cloudflare, choose **Workers & Pages → Create → Pages → Connect to Git** and select `NgugiMuthoni/GBackUp`.
2. Select the production branch `main`.
3. Set the root directory to `pairing-web` and the build output directory to `.`. Leave the build command empty; this site has no build step or runtime dependency. Alternatively, leave the root directory unset and use `pairing-web` as the output directory.
4. Configure `config.js` only after the backend resolver endpoints and CORS allowlist are ready.
5. Deploy and verify `/`, `/pair/test-id`, `/recover/test-id`, `/404.html`, and `/.well-known/assetlinks.json` on the generated Pages hostname.

### Deployment command distinction

The reported `npx wrangler deploy` command deploys a **Worker** (and the reported Worker name `gbackup` corroborates that). It is not the Git-connected Pages deployment path. This repository has no `wrangler.jsonc`, `wrangler.toml`, Worker entry point, or `package.json` deploy script. Do not run `wrangler deploy` for this site. Use the Git-connected Pages project settings above; do not configure a Worker build for the repository.

## Android App Links

The Pages association-file location is `pairing-web/.well-known/assetlinks.json`. Before deployment:

1. Replace the fingerprint placeholder with the SHA-256 fingerprint of the **production app-signing certificate**. Do not use the repository's debug signing key for production.
2. Keep the existing application ID from `android/app/build.gradle.kts` (`com.ngugimuthoni.gbackup`) unless the app's package is intentionally changed.
3. Add Android HTTPS `VIEW` intent filters with `android:autoVerify="true"` for the chosen exact Pages host and `/pair/` and `/recover/` paths. The current app only declares the unverified `gbackup://invite` scheme and does not yet parse these HTTPS routes; it needs corresponding Flutter route handling before the website can open the installed app end to end.
4. Verify `https://YOUR_PROJECT.pages.dev/.well-known/assetlinks.json` returns the JSON directly with no redirect, then test Android domain verification with the production-signed package.

The website's “Open in Gallery App” action links to the current HTTPS URL. Android can route it to the app only after both the manifest filters and certificate association match. Browsers do not provide a reliable general-purpose API for determining whether the app is installed; the page always includes installation guidance and remains usable if the app is absent.

## Local test

Requirements: Node.js with the built-in test runner; no npm packages are installed.

```powershell
Set-Location .\pairing-web
node --test
npx.cmd wrangler@4 pages dev .
```

Open the local Pages URL and try the home page, direct `/pair/{id}` and `/recover/{id}` paths, static assets, and an unknown route. Wrangler Pages Dev is for local testing only; the Git-connected Cloudflare Pages project deploys from the dashboard's configured Git branch. With the default empty API origin, status safely shows unavailable. Resolver integration tests use mocked responses. Real valid/revoked/expired checks require the backend resolver endpoints described above.

## Remaining deployment blockers

- Choose and deploy the Pages project/domain; no production URL is configured here.
- Implement public read-only resolver endpoints and exact-origin CORS in Go.
- Define opaque recovery IDs distinct from the current recovery bearer token.
- Add HTTPS App Link filters and Flutter handling for HTTPS invitation/recovery routes.
- Add the production signing fingerprint to `assetlinks.json` and verify on Android.
- Exercise valid, revoked, expired, offline, app-installed, and app-not-installed behavior with a deployed API and Android device.
