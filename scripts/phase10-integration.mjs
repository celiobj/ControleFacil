import assert from "node:assert/strict";

const apiTargets = {
  nestjs: "http://127.0.0.1:3330",
  go: "http://127.0.0.1:3332",
};
const frontendUrl = "http://127.0.0.1:5174";
const selectedFrontendTarget = process.argv[2] ?? "nestjs";
assert.ok(apiTargets[selectedFrontendTarget], "Pass the test frontend target: nestjs or go.");

async function request(baseUrl, path, options = {}) {
  const headers = new Headers(options.headers);
  if (options.token) headers.set("Authorization", `Bearer ${options.token}`);
  const response = await fetch(`${baseUrl}${path}`, {
    method: options.method ?? "GET",
    headers,
    body: options.body,
  });
  assert.equal(response.status, options.expectedStatus ?? 200, `${options.method ?? "GET"} ${path}`);
  return response;
}

async function json(response) {
  return response.json();
}

async function verifyCors(baseUrl) {
  const response = await request(baseUrl, "/auth/login", {
    method: "OPTIONS",
    expectedStatus: 204,
    headers: {
      Origin: frontendUrl,
      "Access-Control-Request-Method": "POST",
      "Access-Control-Request-Headers": "authorization,content-type",
    },
  });
  assert.equal(response.headers.get("access-control-allow-origin"), "*");
}

async function exerciseBackend(name, baseUrl) {
  const email = `phase10-${name}-${crypto.randomUUID()}@example.test`;
  const password = `Phase10-${crypto.randomUUID()}!`;
  const registration = await request(baseUrl, "/auth/register", {
    method: "POST",
    expectedStatus: 201,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name: "Phase 10 Test User", email, password }),
  });
  const user = await json(registration);
  assert.ok(user.id);

  const login = await request(baseUrl, "/auth/login", {
    method: "POST",
    expectedStatus: 201,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ email, password }),
  });
  const auth = await json(login);
  assert.ok(auth.accessToken);

  const title = `Phase 10 ${name} ${crypto.randomUUID()}`;
  const propertyResponse = await request(baseUrl, "/properties", {
    method: "POST",
    expectedStatus: 201,
    token: auth.accessToken,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      title,
      type: "APARTAMENTO",
      address: "Rua de Teste, 10",
      neighborhood: "Centro",
      city: "Curitiba",
      state: "PR",
    }),
  });
  const property = await json(propertyResponse);
  assert.ok(property.id);
  assert.equal(property.title, title);

  const detail = await json(await request(baseUrl, `/properties/${property.id}`, {
    token: auth.accessToken,
  }));
  assert.equal(detail.title, title);

  const list = await json(await request(baseUrl, "/properties", {
    token: auth.accessToken,
  }));
  assert.ok(list.data.some((item) => item.id === property.id));

  const checklist = await json(await request(baseUrl, `/properties/${property.id}/checklist`, {
    token: auth.accessToken,
  }));
  assert.equal(checklist.progress.total, 56);

  const eventTitle = `Phase 10 event ${name}`;
  const eventResponse = await request(baseUrl, `/properties/${property.id}/events`, {
    method: "POST",
    expectedStatus: 201,
    token: auth.accessToken,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ type: "NOTE", title: eventTitle }),
  });
  const event = await json(eventResponse);
  assert.equal(event.user.name, "Phase 10 Test User");
  const events = await json(await request(baseUrl, `/properties/${property.id}/events`, {
    token: auth.accessToken,
  }));
  assert.ok(events.some((item) => item.id === event.id));

  const fileContents = `Temporary phase 10 document for ${name}`;
  const form = new FormData();
  form.append("type", "OTHER");
  form.append("title", `Phase 10 document ${name}`);
  form.append("file", new Blob([fileContents], { type: "text/plain" }), "phase10-test.txt");
  const document = await json(await request(baseUrl, `/properties/${property.id}/documents`, {
    method: "POST",
    expectedStatus: 201,
    token: auth.accessToken,
    body: form,
  }));
  assert.ok(document.id);

  const documents = await json(await request(baseUrl, `/properties/${property.id}/documents`, {
    token: auth.accessToken,
  }));
  assert.ok(documents.some((item) => item.id === document.id));

  const download = await request(baseUrl, `/documents/${document.id}/download`, {
    token: auth.accessToken,
  });
  assert.equal(await download.text(), fileContents);

  const deletion = await json(await request(baseUrl, `/documents/${document.id}`, {
    method: "DELETE",
    expectedStatus: 200,
    token: auth.accessToken,
  }));
  assert.equal(deletion.deleted, true);

  const dashboard = await json(await request(baseUrl, "/dashboard", {
    token: auth.accessToken,
  }));
  assert.ok(dashboard.propertyCount >= 1);

  return {
    property: { title: property.title, city: property.city, status: property.status },
    checklistTotal: checklist.progress.total,
    eventAuthor: event.user.name,
    dashboardPropertyCount: dashboard.propertyCount,
    documentDownloadedAndDeleted: true,
  };
}

const frontendResponse = await fetch(`${frontendUrl}/`);
assert.equal(frontendResponse.status, 200, "test frontend home page");
const frontendModuleResponse = await fetch(`${frontendUrl}/src/api.ts`);
assert.equal(frontendModuleResponse.status, 200, "frontend API configuration module");
const frontendModule = await frontendModuleResponse.text();
assert.ok(frontendModule.includes(`"${selectedFrontendTarget}"`), "frontend bundle uses the selected test API target");

const results = {};
for (const [name, baseUrl] of Object.entries(apiTargets)) {
  await verifyCors(baseUrl);
  results[name] = await exerciseBackend(name, baseUrl);
}

assert.equal(results.nestjs.property.city, results.go.property.city);
assert.equal(results.nestjs.property.status, results.go.property.status);
assert.equal(results.nestjs.checklistTotal, results.go.checklistTotal);
assert.equal(results.nestjs.eventAuthor, results.go.eventAuthor);
assert.equal(results.nestjs.documentDownloadedAndDeleted, results.go.documentDownloadedAndDeleted);

console.log(`Phase 10 integration passed: frontend target ${selectedFrontendTarget}; NestJS and Go auth, property, checklist, event, document upload/download/delete, dashboard and CORS verified.`);
