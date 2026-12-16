import assert from "node:assert/strict";
import test from "node:test";
import { resolveApiBaseUrl } from "./api-base-url.js";

test("keeps normal HML and PRD API URLs unchanged", () => {
  assert.equal(resolveApiBaseUrl("development", undefined, "localhost", "hml"), "http://localhost:3001");
  assert.equal(resolveApiBaseUrl("production", "go", "app.example", "prd"), "http://app.example:3000");
});

test("routes only explicit Phase 10 targets to isolated local APIs", () => {
  assert.equal(resolveApiBaseUrl("phase10", "nestjs", "localhost", "prd"), "http://127.0.0.1:3330");
  assert.equal(resolveApiBaseUrl("phase10", "go", "localhost", "hml"), "http://127.0.0.1:3332");
});

test("uses the same-origin API for the VPS regardless of the stored environment", () => {
  assert.equal(resolveApiBaseUrl("vps", undefined, "app.example", "prd"), "/api");
  assert.equal(resolveApiBaseUrl("vps", undefined, "app.example", "hml"), "/api");
});

test("refuses Phase 10 mode without a valid local API target", () => {
  assert.throws(() => resolveApiBaseUrl("phase10", undefined, "localhost", "prd"), /VITE_PHASE10_API_TARGET/);
  assert.throws(() => resolveApiBaseUrl("phase10", "prd", "localhost", "prd"), /VITE_PHASE10_API_TARGET/);
});
