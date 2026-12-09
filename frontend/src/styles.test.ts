import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

test("module styles are scoped and preserve the Console shell", async () => {
  const styles = await readFile(new URL("./styles.css", import.meta.url), "utf8");
  assert.equal(/^\s*(html|body|button|input|select|textarea|\*)\s*\{/m.test(styles), false);
  assert.equal(styles.includes(":root"), false);
  assert.equal(styles.includes("@media (max-width: 900px)"), true);
  assert.equal(styles.includes("prefers-reduced-motion"), true);
});
