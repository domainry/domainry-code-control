import { createHash } from "node:crypto";
import { readFile, readdir, writeFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const output = resolve(root, "../internal/httpapi/frontendmodule/assets");
const entry = "praxis-control-module.v0.1.0.js";
const bytes = await readFile(resolve(output, entry));
const source = bytes.toString("utf8");
for (const forbidden of ["process.env.NODE_ENV", "sourceMappingURL=", "BEGIN PRIVATE KEY", "Authorization: Bearer", "@layer base{", ":root,:host{", "*,:after,:before,::backdrop", "button,input,select,optgroup,textarea", ".visible{", ".fixed{", ".container{", ".table{"]) {
  if (source.includes(forbidden)) throw new Error(`frontend asset contains forbidden browser artifact: ${forbidden}`);
}
for (const file of await sourceFiles(resolve(root, "src"))) {
  const content = await readFile(file, "utf8");
  for (const forbidden of ["dangerouslySetInnerHTML", ".innerHTML", "eval(", "new Function(", "localStorage", "sessionStorage"]) {
    if (content.includes(forbidden)) throw new Error(`frontend source contains forbidden sensitive or executable browser sink: ${forbidden}`);
  }
}
const digestBytes = createHash("sha256").update(bytes).digest();
const descriptor = {
  schema: "praxis-console-source-module-v1", module_key: "praxis-control", owner_service: "praxis-control", version: "0.1.0",
  shell_contract_version: "praxis-console-shell-v1", frontend_entry: `/praxis/modules/praxis-control/0.1.0/${entry}`,
  content_digest_sha256: digestBytes.toString("hex"), integrity: `sha256-${digestBytes.toString("base64")}`,
  routes: [{ path: "/code/resources", export: "mountPraxisControlResourcesModule", required_capabilities: ["code.control_resources.read"] }],
  navigation: [{ group: "development", key: "control-resources", route: "/code/resources", icon: "server", labels: { "en-US": "Resources", "zh-CN": "资源", "ja-JP": "リソース" }, required_capabilities: ["code.control_resources.read"] }],
  api_bindings: [{ audience: "praxis-control", path_prefixes: ["/api/control-management/v1/"], methods: ["GET"] }],
  locales: ["en-US", "zh-CN", "ja-JP"], minimum_console_version: "0.1.0",
};
await writeFile(resolve(output, "module.json"), `${JSON.stringify(descriptor, null, 2)}\n`, { mode: 0o644 });

async function sourceFiles(directory) { const result = []; for (const entry of await readdir(directory, { withFileTypes: true })) { const path = resolve(directory, entry.name); if (entry.isDirectory()) result.push(...await sourceFiles(path)); else if (entry.name.endsWith(".ts") || entry.name.endsWith(".tsx")) result.push(path); } return result; }
