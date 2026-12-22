const ID_PATTERN = /^[A-Za-z0-9_-]{1,128}$/;
export const INSTALLATION_GUIDANCE =
  "If GBackUp is not installed, install it from your trusted distribution source and reopen this same link.";

const STATUS_COPY = Object.freeze({
  valid: {
    invitation: {
      title: "Invitation found",
      description:
        "This page does not approve pairing. Open GBackUp to review and request pairing.",
    },
    recovery: {
      title: "Recovery link is current",
      description:
        "This link does not authorize recovery. Phone B must review and approve any recovery request.",
    },
  },
  invalid: {
    invitation: {
      title: "Invitation not recognized",
      description: "No pairing was started. Check that the link was copied correctly.",
    },
    recovery: {
      title: "Recovery link not recognized",
      description: "No recovery request was submitted.",
    },
  },
  revoked: {
    invitation: {
      title: "Invitation revoked",
      description: "The invitation is no longer available. Ask the owner for a new link.",
    },
    recovery: {
      title: "Recovery link revoked",
      description: "This recovery link is no longer available. Ask Phone B for a new link.",
    },
  },
  expired: {
    invitation: {
      title: "Invitation unavailable",
      description: "This invitation is no longer available.",
    },
    recovery: {
      title: "Recovery link expired",
      description: "Ask Phone B to create a new recovery link.",
    },
  },
  unavailable: {
    invitation: {
      title: "Invitation status unavailable",
      description:
        "The pairing service could not verify this invitation. Try again when the service is available.",
    },
    recovery: {
      title: "Recovery status unavailable",
      description:
        "The pairing service could not verify this recovery link. No recovery request was submitted.",
    },
  },
});

export function parseRoute(pathname) {
  if (pathname === "/") return { type: "home" };

  const match = /^\/(pair|recover)(?:\/(.*))?$/.exec(pathname);
  if (!match) return { type: "not-found" };

  const kind = match[1] === "pair" ? "invitation" : "recovery";
  if (!match[2] || match[2].includes("/")) {
    return { type: "invalid-link", kind };
  }

  let id;
  try {
    id = decodeURIComponent(match[2]);
  } catch {
    return { type: "invalid-link", kind };
  }

  if (!ID_PATTERN.test(id)) return { type: "invalid-link", kind };
  return { type: "link", kind, id };
}

function parseApiBase(apiBaseUrl) {
  if (typeof apiBaseUrl !== "string" || apiBaseUrl.trim() === "") return null;

  try {
    const url = new URL(apiBaseUrl);
    const isLocalHttp =
      url.protocol === "http:" &&
      ["localhost", "127.0.0.1", "[::1]", "::1"].includes(url.hostname);
    if (
      (url.protocol !== "https:" && !isLocalHttp) ||
      url.username !== "" ||
      url.password !== "" ||
      (url.pathname !== "/" && url.pathname !== "") ||
      url.search !== "" ||
      url.hash !== ""
    ) {
      return null;
    }
    return url;
  } catch {
    return null;
  }
}

function publicStatus(value) {
  return ["valid", "invalid", "revoked", "expired"].includes(value)
    ? value
    : "unavailable";
}

export async function resolveLink(route, config, fetchImpl = globalThis.fetch) {
  if (route.type !== "link") return { kind: route.kind, status: "invalid" };

  const base = parseApiBase(config?.apiBaseUrl);
  const pathTemplate = config?.resolverPaths?.[route.kind];
  if (
    !base ||
    typeof pathTemplate !== "string" ||
    !pathTemplate.startsWith("/") ||
    !pathTemplate.includes("{id}")
  ) {
    return { kind: route.kind, status: "unavailable" };
  }

  const path = pathTemplate.replace("{id}", encodeURIComponent(route.id));
  const endpoint = new URL(path, base);
  if (endpoint.origin !== base.origin) {
    return { kind: route.kind, status: "unavailable" };
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 8000);
  try {
    const response = await fetchImpl(endpoint, {
      method: "GET",
      mode: "cors",
      credentials: "omit",
      cache: "no-store",
      redirect: "error",
      signal: controller.signal,
      headers: { Accept: "application/json" },
    });
    if (response.status === 404) {
      return { kind: route.kind, status: "invalid" };
    }
    if (response.status === 410) {
      return { kind: route.kind, status: "expired" };
    }
    if (!response.ok) return { kind: route.kind, status: "unavailable" };

    const body = await response.json();
    return { kind: route.kind, status: publicStatus(body?.status) };
  } catch {
    return { kind: route.kind, status: "unavailable" };
  } finally {
    clearTimeout(timeout);
  }
}

export function statusCopy(kind, status) {
  return STATUS_COPY[status]?.[kind] ?? STATUS_COPY.unavailable[kind];
}

export function appLinkTarget(currentUrl) {
  try {
    const url = new URL(currentUrl);
    return url.protocol === "https:" || url.protocol === "http:"
      ? url.href
      : "/";
  } catch {
    return "/";
  }
}

export function shouldOfferAppOpen(kind, status) {
  return kind === "invitation" && status === "valid";
}

function textElement(tag, text, className) {
  const element = document.createElement(tag);
  element.textContent = text;
  if (className) element.className = className;
  return element;
}

function renderHome(root) {
  const card = document.createElement("section");
  card.className = "card";
  card.append(textElement("p", "Private device pairing", "eyebrow"));
  card.append(textElement("h1", "Pair your devices securely"));
  card.append(
    textElement(
      "p",
      "Open a GBackUp invitation link to check its status. A link identifies an invitation; it does not authorize access to media or approve a device.",
      "description",
    ),
  );
  card.append(
    textElement(
      "p",
      "Recovery links are separate. Phone B must explicitly approve every recovery request.",
      "home-note",
    ),
  );
  root.replaceChildren(card);
}

export function renderPage(root, route, result, currentUrl) {
  if (route.type === "home") {
    renderHome(root);
    return;
  }

  const kind = route.kind ?? "invitation";
  const status =
    route.type === "invalid-link" || route.type === "not-found"
      ? "invalid"
      : result.status;
  const copy = statusCopy(kind, status);
  const card = document.createElement("section");
  card.className = "card";
  card.append(
    textElement(
      "p",
      kind === "recovery" ? "Primary device recovery" : "Phone B invitation",
      "eyebrow",
    ),
  );
  card.append(textElement("h1", kind === "recovery" ? "Recover a device" : "Pair a backup phone"));

  const statusBox = document.createElement("div");
  statusBox.className = "status";
  statusBox.setAttribute("role", "status");
  statusBox.setAttribute("aria-live", "polite");
  statusBox.append(textElement("p", copy.title, "status-title"));
  statusBox.append(textElement("p", copy.description, "status-description"));
  card.append(statusBox);

  if (route.type === "link" && shouldOfferAppOpen(kind, status)) {
    const actions = document.createElement("div");
    actions.className = "actions";
    const openLink = textElement("a", "Open in Gallery App", "button");
    openLink.href = appLinkTarget(currentUrl);
    actions.append(openLink);
    card.append(actions);
    card.append(
      textElement("p", INSTALLATION_GUIDANCE, "install-note"),
    );
  }

  root.replaceChildren(card);
}

async function start() {
  const root = document.querySelector("#app");
  if (!root) return;

  const route = parseRoute(window.location.pathname);
  if (route.type === "home") {
    renderPage(root, route);
    return;
  }
  if (route.type !== "link") {
    renderPage(root, route);
    return;
  }

  const result = await resolveLink(route, window.GBACKUP_PAIRING_CONFIG);
  renderPage(root, route, result, window.location.href);
}

if (typeof window !== "undefined" && typeof document !== "undefined") {
  void start();
}
