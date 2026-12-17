import { after, test } from "node:test";
import { strict as assert } from "node:assert";
import { fileURLToPath } from "node:url";
import React from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createServer } from "vite";

globalThis.window = { location: { hostname: "localhost", pathname: "/" } };
globalThis.sessionStorage = { getItem: () => null };
let role = "CONSULTA";
globalThis.localStorage = {
  getItem: (key) => key === "token_prd"
    ? `x.${Buffer.from(JSON.stringify({ role })).toString("base64url")}.x`
    : null,
};

const server = await createServer({
  root: fileURLToPath(new URL("..", import.meta.url)),
  server: { middlewareMode: true },
  resolve: { alias: { "react-router-dom": "react-router" } },
  ssr: { noExternal: ["@mui/icons-material"] },
  plugins: [{
    name: "test-icons",
    enforce: "pre",
    resolveId: (id) => id.startsWith("@mui/icons-material/") ? "\0test-icon" : null,
    load: (id) => id === "\0test-icon" ? "export default function Icon() { return null }" : null,
  }],
  appType: "custom",
  logLevel: "silent",
});
after(() => server.close());

const load = async (name) => (await server.ssrLoadModule(`/src/${name}.tsx`)).default;
const { MemoryRouter, Route, Routes } = await server.ssrLoadModule("react-router");

function render(element, entries = [], path = "/properties/p1") {
  const client = new QueryClient();
  for (const [key, data] of entries) client.setQueryData(key, data);
  return renderToStaticMarkup(
    React.createElement(QueryClientProvider, { client },
      React.createElement(MemoryRouter, { initialEntries: [path] },
        React.createElement(Routes, null,
          React.createElement(Route, { path: "*", element }),
        ),
      ),
    ),
  );
}

test("CONSULTA sees partners and expenses without mutation controls", async () => {
  const Partners = await load("PartnersPage");
  const Expenses = await load("ExpensesPage");
  const partners = render(React.createElement(Partners), [
    [["partners"], [{ id: "p", name: "Parceiro teste", type: "CORRETOR" }]],
  ]);
  assert.match(partners, /Parceiro teste/);
  assert.doesNotMatch(partners, /<form|>Editar<|>Excluir</);
  const expenses = render(React.createElement(Expenses), [
    [["properties"], { data: [{ id: "p1", status: "EM_ANALISE" }] }],
    [["expenses"], [{ id: "e", propertyId: "p1", description: "Despesa teste", amount: 10, date: "2026-01-01", status: "PENDENTE" }]],
  ]);
  assert.match(expenses, /Despesa teste/);
  assert.doesNotMatch(expenses, /<form|>Excluir<|aria-label="Situação da despesa/);
});

test("CONSULTA cannot open property, checklist or purchase/sale write forms", async () => {
  const App = await load("App");
  const Checklist = await load("ChecklistPage");
  const Purchase = await load("PurchaseTransaction");
  const Sale = await load("SaleTransaction");
  const app = render(React.createElement(App), [
    [["properties"], { data: [{ id: "p1", code: "CF-1", title: "Imóvel teste", city: "Cidade", neighborhood: "Centro", status: "EM_ANALISE", type: "CASA" }] }],
  ], "/properties");
  assert.match(app, /Imóvel teste/);
  assert.doesNotMatch(app, /Novo imóvel|>Editar<|>Excluir<|Criar usuário/);
  const checklist = render(React.createElement(Checklist), [
    [["checklist", undefined], { items: [{ id: "i", phase: "Fase", stage: "Etapa", task: "Tarefa teste", status: "PENDENTE" }] }],
  ]);
  assert.match(checklist, /Tarefa teste/);
  assert.doesNotMatch(checklist, /<form|Novo item|aria-label="Atribuir|<select/);
  assert.doesNotMatch(render(React.createElement(Purchase)), /<form/);
  assert.doesNotMatch(render(React.createElement(Sale)), /<form/);
});

test("CONSULTA sees documents, events and scenarios without write controls", async () => {
  const Operation = await load("PropertyOperationTab");
  const property = { expenses: [], renovations: [] };
  for (const [tab, data, text] of [
    ["documents", [{ id: "d", title: "Documento teste", type: "OUTRO", status: "VALIDADO" }], "Documento teste"],
    ["timeline", [{ id: "e", title: "Evento teste", occurredAt: "2026-01-01" }], "Evento teste"],
    ["scenarios", [{ id: "s", name: "Cenário teste", status: "ACTIVE" }], "Cenário teste"],
  ]) {
    const client = new QueryClient();
    client.setQueryData(["property-v2", "p1", tab], data);
    const html = renderToStaticMarkup(
      React.createElement(QueryClientProvider, { client },
        React.createElement(MemoryRouter, { initialEntries: ["/properties/p1"] },
          React.createElement(Routes, null,
            React.createElement(Route, {
              path: "/properties/:propertyId",
              element: React.createElement(Operation, { tab, property }),
            }),
          ),
        ),
      ),
    );
    assert.match(html, new RegExp(text));
    assert.doesNotMatch(html, /<form|>Excluir<|>Salvar<|<select/);
  }
});

test("ADMIN and INVESTIDOR retain partner write controls", async () => {
  const Partners = await load("PartnersPage");
  for (const writableRole of ["ADMIN", "INVESTIDOR"]) {
    role = writableRole;
    const html = render(React.createElement(Partners), [
      [["partners"], [{ id: "p", name: "Parceiro teste", type: "CORRETOR" }]],
    ]);
    assert.match(html, /<form/);
    assert.match(html, />Editar</);
    assert.match(html, />Excluir</);
  }
  role = "CONSULTA";
});

test("mobile navigation exposes properties, expenses and logout, with writable property actions", async () => {
  role = "ADMIN";
  const App = await load("App");
  const html = render(React.createElement(App), [
    [["properties"], { data: [{ id: "p1", code: "CF-1", title: "Imóvel teste", city: "Cidade", neighborhood: "Centro", status: "EM_ANALISE", type: "CASA" }] }],
  ], "/properties");
  assert.match(html, /aria-label="Navegação mobile"/);
  assert.match(html, /href="\/operations\/expenses"/);
  assert.match(html, />Sair<\/button>/);
  assert.match(html, /Novo imóvel/);
  assert.match(html, />Editar<\/button>/);
  assert.match(html, />Excluir<\/button>/);
  role = "CONSULTA";
});
