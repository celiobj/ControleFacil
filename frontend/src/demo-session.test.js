import { after, test } from "node:test";
import { strict as assert } from "node:assert";
import { fileURLToPath } from "node:url";
import { createServer } from "vite";

function storage() {
  const values = new Map();
  return {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, String(value)),
    removeItem: (key) => values.delete(key),
  };
}

globalThis.window = { location: { hostname: "localhost", pathname: "/" } };
globalThis.localStorage = storage();
globalThis.sessionStorage = storage();

const server = await createServer({
  root: fileURLToPath(new URL("..", import.meta.url)),
  server: { middlewareMode: true },
  appType: "custom",
  logLevel: "silent",
});
after(() => server.close());

test("demo routes requests locally and clears its data on logout", async () => {
  const { api, startDemoSession, endDemoSession, isDemoSession, getUserRole } =
    await server.ssrLoadModule("/src/api.ts");
  let networkCalls = 0;
  api.defaults.adapter = async () => {
    networkCalls++;
    throw new Error("unexpected network request");
  };

  localStorage.setItem("token_prd", "real-token");
  startDemoSession();
  assert.equal(isDemoSession(), true);
  assert.equal(getUserRole(), "ADMIN");
  assert.equal(localStorage.getItem("token_prd"), null);
  const first = await api.get("/properties");
  assert.ok(Array.isArray(first.data.data));
  const propertyId = first.data.data[0].id;
  await api.post("/partners", { name: "Parceiro temporário", type: "CORRETOR" });
  assert.ok((await api.get("/partners")).data.some((item) => item.name === "Parceiro temporário"));

  const form = new FormData();
  form.append("title", "Arquivo de teste");
  form.append("type", "OUTRO");
  form.append("file", new File([new Uint8Array([0, 1, 128, 255])], "teste.pdf", { type: "application/pdf" }));
  const uploaded = await api.post(`/properties/${propertyId}/documents`, form);
  const download = await api.get(`/documents/${uploaded.data.id}/download`, { responseType: "blob" });
  assert.deepEqual(new Uint8Array(await download.data.arrayBuffer()), new Uint8Array([0, 1, 128, 255]));
  const report = await api.get("/reports/profit.csv", { responseType: "blob" });
  assert.match(await report.data.text(), /codigo;imovel;custo_total/);
  await assert.rejects(api.get("/endpoint-not-supported-by-demo"));
  assert.equal(networkCalls, 0);

  endDemoSession();
  assert.equal(isDemoSession(), false);
  startDemoSession();
  assert.ok(!(await api.get("/partners")).data.some((item) => item.name === "Parceiro temporário"));
  assert.equal((await api.get(`/properties/${propertyId}/documents`)).data.length, 0);
  sessionStorage.setItem("controle_facil_demo_data_v1", "{");
  await assert.rejects(api.get("/properties"), /Não foi possível ler os dados/);
  assert.equal(sessionStorage.getItem("controle_facil_demo_data_v1"), "{");
  endDemoSession();
  await assert.rejects(api.get("/properties"), /unexpected network request/);
  assert.equal(networkCalls, 1);
});
