import { test } from "node:test";
import { strict as assert } from "node:assert";
import { roleFromToken } from "./auth-role.js";

test("extracts a known role for presentation and fails closed on invalid input", () => {
  const token = (role) => `header.${Buffer.from(JSON.stringify({ role })).toString("base64url")}.signature`;
  assert.equal(roleFromToken(token("CONSULTA")), "CONSULTA");
  assert.equal(roleFromToken(token("ADMIN")), "ADMIN");
  assert.equal(roleFromToken(token("INVESTIDOR")), "INVESTIDOR");
  assert.equal(roleFromToken(token("OTHER")), null);
  assert.equal(roleFromToken("invalid"), null);
  assert.equal(roleFromToken(null), null);
});
