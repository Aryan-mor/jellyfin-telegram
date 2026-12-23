import fs from "node:fs";
import path from "node:path";

const artifacts = "artifacts";
const dist = "dist";
const MAC_YML = new Set(["latest-mac.yml", "nightly-mac.yml"]);
const SKIP = new Set(["builder-debug.yml", "builder-effective-config.yaml"]);

const walk = (dir, files = []) => {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      walk(full, files);
    } else {
      files.push(full);
    }
  }
  return files;
};

const parseUpdateYml = (text) => {
  const version = text.match(/^version:\s*(.+)$/m)?.[1]?.trim() ?? "";
  const releaseDate = text.match(/^releaseDate:\s*(.+)$/m)?.[1]?.trim();
  const files = [];
  const fileRe =
    /-\s+url:\s*(.+)\r?\n\s+sha512:\s*(.+)\r?\n\s+size:\s*(\d+)(?:\r?\n\s+blockMapSize:\s*(\d+))?/g;
  let match = fileRe.exec(text);
  while (match) {
    files.push({
      url: match[1].trim(),
      sha512: match[2].trim(),
      size: match[3].trim(),
      blockMapSize: match[4]?.trim(),
    });
    match = fileRe.exec(text);
  }
  return { version, releaseDate, files };
};

const dumpUpdateYml = (info) => {
  const zip =
    info.files.find(
      (file) => file.url.endsWith(".zip") && !file.url.includes("arm64"),
    ) ??
    info.files.find((file) => file.url.endsWith(".zip")) ??
    info.files[0];
  const lines = [`version: ${info.version}`, "files:"];
  for (const file of info.files) {
    lines.push(`  - url: ${file.url}`);
    lines.push(`    sha512: ${file.sha512}`);
    lines.push(`    size: ${file.size}`);
    if (file.blockMapSize) {
      lines.push(`    blockMapSize: ${file.blockMapSize}`);
    }
  }
  if (zip) {
    lines.push(`path: ${zip.url}`);
    lines.push(`sha512: ${zip.sha512}`);
  }
  if (info.releaseDate) {
    lines.push(`releaseDate: ${info.releaseDate}`);
  }
  return `${lines.join("\n")}\n`;
};

const mergeMacYml = (existing, incoming) => {
  const left = parseUpdateYml(existing);
  const right = parseUpdateYml(incoming);
  const seen = new Set();
  const files = [];
  for (const file of [...left.files, ...right.files]) {
    if (seen.has(file.url)) {
      continue;
    }
    seen.add(file.url);
    files.push(file);
  }
  return dumpUpdateYml({
    version: left.version || right.version,
    releaseDate: left.releaseDate || right.releaseDate,
    files,
  });
};

fs.mkdirSync(dist, { recursive: true });
if (!fs.existsSync(artifacts)) {
  throw new Error("artifacts folder is missing");
}

for (const file of walk(artifacts)) {
  const name = path.basename(file);
  if (SKIP.has(name)) {
    continue;
  }
  const dest = path.join(dist, name);
  if (MAC_YML.has(name) && fs.existsSync(dest)) {
    fs.writeFileSync(
      dest,
      mergeMacYml(fs.readFileSync(dest, "utf8"), fs.readFileSync(file, "utf8")),
    );
    continue;
  }
  fs.copyFileSync(file, dest);
}
