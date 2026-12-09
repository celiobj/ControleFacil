#!/usr/bin/env node
const fs = require("node:fs");
const path = require("node:path");
const crypto = require("node:crypto");
const readline = require("node:readline");

function inventory(root) {
  if (fs.lstatSync(root).isSymbolicLink() || !fs.statSync(root).isDirectory()) {
    throw new Error("Upload root must be a non-symlink directory");
  }
  const files = new Map();
  function visit(directory, relative) {
    for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
      const file = path.join(directory, entry.name);
      const name = relative ? `${relative}/${entry.name}` : entry.name;
      if (entry.isSymbolicLink()) throw new Error("Symlinks are not supported");
      if (entry.isDirectory()) visit(file, name);
      else if (entry.isFile()) files.set(name, { file, size: fs.statSync(file).size });
      else throw new Error("Upload tree contains a non-regular file");
    }
  }
  visit(root, "");
  return files;
}

function hash(file) {
  return new Promise((resolve, reject) => {
    const digest = crypto.createHash("sha256");
    const stream = fs.createReadStream(file);
    stream.on("data", (chunk) => digest.update(chunk));
    stream.on("error", reject);
    stream.on("end", () => resolve(digest.digest("hex")));
  });
}

async function main() {
  if (![4, 5].includes(process.argv.length)) {
    throw new Error("Usage: node verify-upload-copy.cjs SOURCE DESTINATION [DOCUMENTS.jsonl]");
  }
  const source = inventory(process.argv[2]);
  const destination = inventory(process.argv[3]);
  let missing = 0, extra = 0, changed = 0;
  for (const [name, original] of source) {
    const copy = destination.get(name);
    if (!copy) missing++;
    else if (original.size !== copy.size || await hash(original.file) !== await hash(copy.file)) changed++;
  }
  for (const name of destination.keys()) if (!source.has(name)) extra++;
  const size = (files) => [...files.values()].reduce((total, item) => total + item.size, 0);
  console.log(`Source: ${source.size} files, ${size(source)} bytes`);
  console.log(`Destination: ${destination.size} files, ${size(destination)} bytes`);
  console.log(`Missing: ${missing}; extra: ${extra}; size/SHA-256 differences: ${changed}`);
  let problems = missing + extra + changed;
  if (process.argv[4]) {
    let missingReferences = 0, invalidReferences = 0, withoutPath = 0;
    const lines = readline.createInterface({ input: fs.createReadStream(process.argv[4]), crlfDelay: Infinity });
    for await (const line of lines) {
      if (!line) continue;
      const row = JSON.parse(line);
      if (!Object.hasOwn(row, "file_path") || !Object.hasOwn(row, "file_name") || !Object.hasOwn(row, "file_size")) {
        throw new Error("Document records must include file_path, file_name and file_size");
      }
      if (row.file_path === null || row.file_path === "") { withoutPath++; continue; }
      if (typeof row.file_path !== "string") { invalidReferences++; continue; }
      const normalized = row.file_path.replaceAll("\\", "/");
      if (path.posix.isAbsolute(normalized) || path.win32.isAbsolute(row.file_path) ||
          /^[a-zA-Z]:/.test(row.file_path) || normalized.split("/").includes("..")) {
        invalidReferences++;
        continue;
      }
      const copy = destination.get(path.posix.normalize(normalized));
      if (!copy) missingReferences++;
      else if (row.file_size !== null && (!Number.isSafeInteger(row.file_size) || row.file_size !== copy.size)) invalidReferences++;
    }
    console.log(`Document references missing: ${missingReferences}; invalid/size mismatch: ${invalidReferences}; without path: ${withoutPath}`);
    problems += missingReferences + invalidReferences;
  }
  if (problems) process.exitCode = 1;
}

main().catch((error) => {
  console.error(`Upload verification failed: ${error.message}`);
  process.exitCode = 1;
});
