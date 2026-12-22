import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

import {
  appLinkTarget,
  INSTALLATION_GUIDANCE,
  parseRoute,
  resolveLink,
  shouldOfferAppOpen,
  statusCopy,
} from "../app.js";

const config = {
  apiBaseUrl: "https://api.example.test",
  resolverPaths: {
    invitation: "/v1/public/invitations/{id}",
    recovery: "/v1/public/recoveries/{id}",
  },
};

test("homepage provides an accessible static shell", async () => {
  const html = await readFile(new URL("../index.html", import.meta.url), "utf8");
  assert.match(html, /<html lang="en">/);
  assert.match(html, /<main id="app"/);
  assert.match(html, /role="status"/);
});

test("Cloudflare Pages rewrites direct invitation and recovery paths", async () => {
  const redirects = await readFile(
    new URL("../_redirects", import.meta.url),
    "utf8",
  );
  assert.match(redirects, /^\/pair\/\* \/ 200$/m);
  assert.match(redirects, /^\/recover\/\* \/ 200$/m);
  assert.doesNotMatch(redirects, /\/index\.html/);
});

test("Android asset-links file uses the app package and explicit fingerprint placeholder", async () => {
  const statements = JSON.parse(
    await readFile(
      new URL("../.well-known/assetlinks.json", import.meta.url),
      "utf8",
    ),
  );
  assert.equal(statements[0].target.package_name, "com.ngugimuthoni.gbackup");
  assert.match(
    statements[0].target.sha256_cert_fingerprints[0],
    /^REPLACE_WITH_SHA256_FINGERPRINT/,
  );
});

test("parses permanent invitation and recovery paths directly", () => {
  assert.deepEqual(parseRoute("/pair/abc_123-xy"), {
    type: "link",
    kind: "invitation",
    id: "abc_123-xy",
  });
  assert.deepEqual(parseRoute("/recover/recovery_123"), {
    type: "link",
    kind: "recovery",
    id: "recovery_123",
  });
});

test("rejects malformed, encoded-slash, and unsupported link paths", () => {
  assert.equal(parseRoute("/pair/%2Fetc").type, "invalid-link");
  assert.deepEqual(parseRoute("/recover/"), {
    type: "invalid-link",
    kind: "recovery",
  });
  assert.equal(parseRoute("/pair/id/extra").type, "invalid-link");
  assert.equal(parseRoute("/unknown/id").type, "not-found");
});

test("does not contact the backend for malformed identifiers", async () => {
  let requested = false;
  const route = parseRoute("/pair/bad.id");
  const result = await resolveLink(route, config, async () => {
    requested = true;
  });
  assert.equal(result.status, "invalid");
  assert.equal(requested, false);
});

test("resolves a valid invitation without credentials or raw response exposure", async () => {
  let requestUrl;
  let requestOptions;
  const result = await resolveLink(
    parseRoute("/pair/invitation_1"),
    config,
    async (url, options) => {
      requestUrl = url;
      requestOptions = options;
      return {
        ok: true,
        status: 200,
        json: async () => ({
          status: "valid",
          ownerId: "must-not-be-rendered",
          privateKey: "must-not-be-rendered",
        }),
      };
    },
  );
  assert.equal(result.status, "valid");
  assert.equal(
    requestUrl.href,
    "https://api.example.test/v1/public/invitations/invitation_1",
  );
  assert.equal(requestOptions.credentials, "omit");
  assert.equal(requestOptions.method, "GET");
  assert.equal(Object.hasOwn(requestOptions.headers, "Authorization"), false);
});

test("maps revoked and expired service results to safe public states", async () => {
  const revoked = await resolveLink(
    parseRoute("/pair/revoked"),
    config,
    async () => ({
      ok: true,
      status: 200,
      json: async () => ({ status: "revoked", internal: "hidden" }),
    }),
  );
  const expired = await resolveLink(
    parseRoute("/recover/expired"),
    config,
    async () => ({ ok: false, status: 410 }),
  );
  assert.equal(revoked.status, "revoked");
  assert.equal(expired.status, "expired");
  assert.equal(statusCopy("recovery", expired.status).title, "Recovery link expired");
});

test("valid recovery link still requires Phone B approval", async () => {
  const result = await resolveLink(
    parseRoute("/recover/recovery_123"),
    config,
    async () => ({
      ok: true,
      status: 200,
      json: async () => ({ status: "valid" }),
    }),
  );
  assert.equal(result.status, "valid");
  assert.match(statusCopy("recovery", result.status).description, /Phone B/);
  assert.equal(shouldOfferAppOpen("recovery", result.status), false);
});

test("maps unknown IDs and an unavailable backend safely", async () => {
  const invalid = await resolveLink(
    parseRoute("/pair/unknown"),
    config,
    async () => ({ ok: false, status: 404 }),
  );
  const unavailable = await resolveLink(
    parseRoute("/pair/offline"),
    config,
    async () => {
      throw new Error("backend host details must not be exposed");
    },
  );
  assert.equal(invalid.status, "invalid");
  assert.equal(unavailable.status, "unavailable");
  assert.doesNotMatch(
    statusCopy("invitation", unavailable.status).description,
    /backend host details/,
  );
});

test("fails closed when the API origin is unset or insecure", async () => {
  let requested = false;
  const fetchImpl = async () => {
    requested = true;
  };
  const route = parseRoute("/recover/id");
  assert.equal(
    (await resolveLink(route, { ...config, apiBaseUrl: "" }, fetchImpl)).status,
    "unavailable",
  );
  assert.equal(
    (
      await resolveLink(
        route,
        { ...config, apiBaseUrl: "http://api.example.test" },
        fetchImpl,
      )
    ).status,
    "unavailable",
  );
  assert.equal(requested, false);
});

test("app action uses the same HTTPS URL and does not infer installation", () => {
  const link = "https://gbackup.pages.dev/pair/id";
  assert.equal(appLinkTarget(link), link);
  assert.equal(appLinkTarget("javascript:alert(1)"), "/");
  assert.equal(shouldOfferAppOpen("invitation", "valid"), true);
  assert.equal(shouldOfferAppOpen("invitation", "revoked"), false);
  assert.match(
    statusCopy("invitation", "valid").description,
    /does not approve pairing/,
  );
  assert.match(INSTALLATION_GUIDANCE, /not installed/i);
});
