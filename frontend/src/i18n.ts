import type { SupportedLocale } from "./contracts";
import { enUS } from "./locales/en-US";
import { jaJP } from "./locales/ja-JP";
import type { MessageKey, MessageShape } from "./locales/types";
import { zhCN } from "./locales/zh-CN";

const catalogs: Record<SupportedLocale, MessageShape> = { "en-US": enUS, "zh-CN": zhCN, "ja-JP": jaJP };

export function resolveLocale(value: string): SupportedLocale {
  const normalized = value.trim().toLowerCase();
  if (normalized === "zh" || normalized.startsWith("zh-")) return "zh-CN";
  if (normalized === "ja" || normalized.startsWith("ja-")) return "ja-JP";
  return "en-US";
}

export interface Translator {
  locale: SupportedLocale;
  text(key: MessageKey, parameters?: Record<string, string | number>): string;
  dateTime(value: number): string;
  bytes(value: number): string;
  number(value: number): string;
  duration(value: number): string;
}

export function translator(localeValue: string): Translator {
  const locale = resolveLocale(localeValue); const messages = catalogs[locale];
  const dates = new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" });
  const numbers = new Intl.NumberFormat(locale);
  const bytes = new Intl.NumberFormat(locale, { maximumFractionDigits: 1 });
  return {
    locale,
    text(key, parameters = {}) { return Object.entries(parameters).reduce((value, [name, replacement]) => value.replaceAll(`{${name}}`, String(replacement)), messages[key]); },
    dateTime(value) { return dates.format(new Date(value)); },
    bytes(value) { const units = ["B", "KiB", "MiB", "GiB", "TiB"]; let amount = value; let unit = units[0]; for (let index = 1; index < units.length && amount >= 1024; index += 1) { amount /= 1024; unit = units[index]; } return `${bytes.format(amount)} ${unit}`; },
    number(value) { return numbers.format(value); },
    duration(value) { if (value >= 3_600_000 && value % 3_600_000 === 0) return this.text("hourShort", { value: numbers.format(value / 3_600_000) }); if (value >= 60_000 && value % 60_000 === 0) return this.text("minuteShort", { value: numbers.format(value / 60_000) }); return this.text("secondShort", { value: numbers.format(Math.round(value / 1000)) }); },
  };
}
