import assert from "node:assert/strict";
import test from "node:test";
import { resolveLocale, translator } from "./i18n";

test("locale resolution and formatting stay in the source-owned frontend", () => {
  assert.equal(resolveLocale("zh-Hans-CN"), "zh-CN");
  assert.equal(resolveLocale("ja"), "ja-JP");
  assert.equal(resolveLocale("fr-FR"), "en-US");
  assert.equal(translator("zh-CN").text("tenantBoundaryDescription").includes("租户身份"), true);
  assert.equal(translator("ja-JP").text("executionProfile"), "実行プロファイル");
  assert.equal(translator("en-US").bytes(8_589_934_592), "8 GiB");
});
