// What Page.OnResourceFailed hears of a page: what its Content Security
// Policy blocked, what did not load, and, in an untrusted page, a WebRTC
// connection it tried to make, which a script of MyGo's tells Go in pages
// whose window has a listener (resources-script.ts).

/** A message posted to Go. */
export interface ResourceMessage {
  t: "resource";
  /** The URL, or its scheme alone where the engine tells no more. */
  u: string;
  /** Go's ResourceKind. */
  k: string;
  /** It was blocked, and not only missing. */
  b?: true;
  /** The URL and line of the code that asked for it. */
  s?: string;
  n?: number;
}

export type Tell = (m: ResourceMessage) => void;

/** The page's window, as the hook uses it. */
export interface Scope {
  addEventListener(type: string, listener: (e: any) => void, capture: boolean): void;
}

/** Of a policy's directives, less their -elem and -attr. */
const DIRECTIVES: Record<string, string> = {
  "img-src": "image",
  "script-src": "script",
  "style-src": "style",
  "font-src": "font",
  "media-src": "media",
  "connect-src": "connect",
  "frame-src": "frame",
  "child-src": "frame",
  "object-src": "object",
  "worker-src": "worker",
  "form-action": "form",
};

/** Of the elements whose load fires an error event. */
const ELEMENTS: Record<string, string> = {
  IMG: "image",
  IMAGE: "image",
  INPUT: "image",
  SCRIPT: "script",
  VIDEO: "media",
  AUDIO: "media",
  SOURCE: "media",
  TRACK: "media",
  IFRAME: "frame",
  OBJECT: "object",
  EMBED: "object",
};

/** URLs longer than this, as data: ones, are cut. */
const MAX_URL = 1024;

const cut = (s: unknown) => String(s ?? "").slice(0, MAX_URL);

export function hookResources(scope: Scope, tell: Tell): void {
  scope.addEventListener("securitypolicyviolation", (e) => tell(violation(e)), true);
  // A resource's error event does not bubble, and an uncaught error's is the
  // window's own.
  scope.addEventListener("error", (e) => {
    const m = e.target !== scope && failure(e.target);
    if (m) tell(m);
  }, true);
}

function violation(e: any): ResourceMessage {
  const directive = String(e.effectiveDirective ?? "").replace(/-(elem|attr)$/, "");
  const m: ResourceMessage = { t: "resource", u: cut(e.blockedURI), k: DIRECTIVES[directive] ?? "other", b: true };
  if (e.sourceFile) m.s = cut(e.sourceFile);
  if (e.lineNumber) m.n = e.lineNumber;
  return m;
}

function failure(el: any): ResourceMessage | null {
  const tag = String(el?.tagName ?? "").toUpperCase();
  const kind = tag === "LINK" ? (/\bstylesheet\b/i.test(el.rel) ? "style" : "other") : ELEMENTS[tag];
  if (!kind) return null;
  const href = el.href?.baseVal ?? el.href;
  const url = el.currentSrc || el.src || el.data || href;
  return url ? { t: "resource", u: cut(url), k: kind } : null;
}

/**
 * What stands for RTCPeerConnection in an untrusted page, which has none:
 * it tells whom the page wanted to reach and throws, as a browser whose user
 * turned WebRTC off.
 */
export function refusedPeer(tell: Tell): new (config?: any) => never {
  return class RTCPeerConnection {
    constructor(config?: any) {
      let urls: string[] = [];
      try {
        urls = [...(config?.iceServers ?? [])].flatMap((s: any) => s?.urls ?? s?.url ?? []);
      } catch {
        // Not a configuration.
      }
      for (const u of urls.length ? urls.slice(0, 8) : [""]) tell({ t: "resource", u: cut(u), k: "webrtc", b: true });
      throw new DOMException("WebRTC is off in this page", "NotAllowedError");
    }
  } as any;
}
