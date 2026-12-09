import type { enUS } from "./en-US";
export type MessageKey = keyof typeof enUS;
export type MessageShape = { [Key in MessageKey]: string };
