const { test } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { spawnSync } = require("node:child_process");

test("compares synthetic uploads and document references", (t) => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), "upload-check-test-"));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  const source = path.join(root, "source");
  const destination = path.join(root, "destination");
  const relative = path.join("properties", "test", "stored file.txt");
  for (const dir of [source, destination]) {
    fs.mkdirSync(path.dirname(path.join(dir, relative)), { recursive: true });
    fs.writeFileSync(path.join(dir, relative), "synthetic");
  }
  const jsonl = path.join(root, "documents.jsonl");
  const record = { file_path: "properties/test/stored file.txt", file_name: "original.txt", file_size: 9 };
  fs.writeFileSync(jsonl, JSON.stringify(record) + "\n");
  const run = () => spawnSync(process.execPath, [path.join(__dirname, "verify-upload-copy.cjs"), source, destination, jsonl], { encoding: "utf8" });
  assert.equal(run().status, 0);
  fs.writeFileSync(path.join(destination, relative), "different");
  assert.notEqual(run().status, 0);
  fs.writeFileSync(path.join(destination, relative), "synthetic");
  fs.appendFileSync(jsonl, JSON.stringify({ ...record, file_path: "missing.txt" }) + "\n");
  fs.appendFileSync(jsonl, JSON.stringify({ ...record, file_path: "../outside.txt" }) + "\n");
  const result = run();
  assert.equal(result.status, 1);
  assert.match(result.stdout, /references missing: 1; invalid\/size mismatch: 1/);
});
