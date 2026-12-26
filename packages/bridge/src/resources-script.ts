// Entry point of the script MyGo injects at document start, after the
// bridge, into the pages of a window whose page has Page.OnResourceFailed
// listeners, their iframes included, and runs in the page that shows as the
// first listener comes (resources.ts). The Go side wraps the bundle in a
// function that defines __MYGO_RESOURCES__.
import { hookResources, refusedPeer, type Tell } from "./resources";
import { transport } from "./transport";

declare const __MYGO_RESOURCES__: {
  /** Prefixes every message, as the bridge's. */
  secret: string;
  /** The page is untrusted, and has no WebRTC. */
  untrusted: boolean;
};

(() => {
  const w = window as any;
  const installed = Symbol.for("mygo.resources");
  if (w[installed]) return;
  const { secret, untrusted } = __MYGO_RESOURCES__;
  let tell: Tell;
  if (w === w.top) {
    const raw = transport(w);
    if (!raw) return;
    tell = (m) => raw.post(secret + JSON.stringify(m));
  } else {
    // Only the page's own document talks to Go. It takes what those of its
    // origin have to tell, such as a srcdoc.
    let up: Tell | undefined;
    try {
      up = w.top[installed];
    } catch {
      // Another origin's.
    }
    if (!up) return;
    tell = up;
  }
  Object.defineProperty(w, installed, { value: tell });
  hookResources(w, tell);
  if (untrusted) {
    Object.defineProperty(w, "RTCPeerConnection", { value: refusedPeer(tell), writable: true, configurable: true });
  }
})();
