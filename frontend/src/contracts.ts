export const controlAudience = "praxis-control" as const;
export const controlCapability = "code.control_resources.read" as const;

export type SupportedLocale = "en-US" | "zh-CN" | "ja-JP";

export interface BrokerRequest {
  audience: typeof controlAudience;
  path: string;
  init?: RequestInit;
}

export interface PraxisControlHost {
  locale: string;
  hasCapability(capability: string): boolean;
  request(input: BrokerRequest): Promise<Response>;
}

export interface MountedPraxisControlModule { unmount(): void }

export function assertHost(value: PraxisControlHost): void {
  if (!value || typeof value.locale !== "string" || typeof value.hasCapability !== "function" || typeof value.request !== "function") {
    throw new TypeError("Praxis Control host contract is invalid");
  }
}
