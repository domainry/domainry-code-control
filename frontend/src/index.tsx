import React from "react";
import { createRoot } from "react-dom/client";
import { ControlResourcesPage } from "./ControlResourcesPage";
import { assertHost, controlCapability, type MountedPraxisControlModule, type PraxisControlHost } from "./contracts";
import styles from "./styles.css?inline";

const styleMarker = "praxis-control-module-v0.1.0";
let mountCount = 0;
type Mount = (container: HTMLElement, host: PraxisControlHost) => MountedPraxisControlModule;
type SourceModuleRegistration = { moduleKey: string; ownerService: string; version: string; exports: Record<string, Mount> };
declare global { interface Window { __PRAXIS_CONSOLE_SOURCE_MODULE_REGISTRY_V1__?: { register(value: SourceModuleRegistration): void } } }

export function mountPraxisControlResourcesModule(container: HTMLElement, host: PraxisControlHost): MountedPraxisControlModule {
  if (!(container instanceof HTMLElement)) throw new TypeError("Praxis Control mount container is invalid");
  assertHost(host);
  if (!host.hasCapability(controlCapability)) throw new TypeError("Praxis Control capability is missing");
  ensureStyles(); mountCount += 1;
  const root = createRoot(container); root.render(<ControlResourcesPage host={host} />);
  let mounted = true;
  return { unmount() { if (!mounted) return; mounted = false; root.unmount(); mountCount -= 1; if (mountCount === 0) document.querySelector(`style[data-praxis-module="${styleMarker}"]`)?.remove(); } };
}

function ensureStyles() { if (document.querySelector(`style[data-praxis-module="${styleMarker}"]`)) return; const element = document.createElement("style"); element.dataset.praxisModule = styleMarker; element.textContent = styles; document.head.append(element); }
window.__PRAXIS_CONSOLE_SOURCE_MODULE_REGISTRY_V1__?.register({ moduleKey: "praxis-control", ownerService: "praxis-control", version: "0.1.0", exports: { mountPraxisControlResourcesModule } });
export type { MountedPraxisControlModule, PraxisControlHost } from "./contracts";
