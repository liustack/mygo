import { expect, test } from "bun:test";
import { hookResources, refusedPeer, type ResourceMessage } from "./resources";

function setup() {
  const listeners: Record<string, (e: any) => void> = {};
  const scope = { addEventListener: (type: string, fn: (e: any) => void, capture: boolean) => capture && (listeners[type] = fn) };
  const sent: ResourceMessage[] = [];
  hookResources(scope, (m) => sent.push(m));
  return { scope, sent, fire: (type: string, e: any) => listeners[type]!(e) };
}

test("what the policy blocked is told with its kind and who asked", () => {
  const { sent, fire } = setup();
  fire("securitypolicyviolation", { blockedURI: "https://a.example/x.js", effectiveDirective: "script-src-elem" });
  fire("securitypolicyviolation", { blockedURI: "https://a.example/", effectiveDirective: "connect-src", sourceFile: "app://p/", lineNumber: 7 });
  fire("securitypolicyviolation", { blockedURI: "ws", effectiveDirective: "manifest-src" });
  expect(sent).toEqual([
    { t: "resource", u: "https://a.example/x.js", k: "script", b: true },
    { t: "resource", u: "https://a.example/", k: "connect", b: true, s: "app://p/", n: 7 },
    { t: "resource", u: "ws", k: "other", b: true },
  ]);
});

test("what did not load is told, and an uncaught error is not", () => {
  const { scope, sent, fire } = setup();
  fire("error", { target: scope, message: "x is null" });
  fire("error", { target: { tagName: "img", currentSrc: "", src: "app://p/a.png" } });
  fire("error", { target: { tagName: "LINK", rel: "stylesheet", href: "app://p/a.css" } });
  fire("error", { target: { tagName: "image", href: { baseVal: "b.png" } } });
  fire("error", { target: { tagName: "IMG", src: "data:," + "x".repeat(9999) } });
  fire("error", { target: { tagName: "DIV" } });
  fire("error", { target: null });
  expect(sent.map((m) => [m.k, m.u.slice(0, 13), m.u.length, m.b])).toEqual([
    ["image", "app://p/a.png", 13, undefined],
    ["style", "app://p/a.css", 13, undefined],
    ["image", "b.png", 5, undefined],
    ["image", "data:,xxxxxxx", 1024, undefined],
  ]);
});

test("a WebRTC connection is told and refused", () => {
  const sent: ResourceMessage[] = [];
  const Peer = refusedPeer((m) => sent.push(m));
  expect(() => new Peer({ iceServers: [{ urls: "stun:a" }, { urls: ["turn:b", "turn:c"] }] })).toThrow("WebRTC is off");
  expect(() => new Peer()).toThrow();
  expect(() => new Peer({ iceServers: 5 })).toThrow("WebRTC is off");
  expect(sent.map((m) => [m.k, m.u, m.b])).toEqual([
    ["webrtc", "stun:a", true],
    ["webrtc", "turn:b", true],
    ["webrtc", "turn:c", true],
    ["webrtc", "", true],
    ["webrtc", "", true],
  ]);
});
