import * as DialogPrimitive from "@radix-ui/react-dialog";
import { X } from "lucide-react";
import React, { type ButtonHTMLAttributes, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes } from "react";

export const Button = React.forwardRef<HTMLButtonElement, ButtonHTMLAttributes<HTMLButtonElement> & { variant?: "primary" | "secondary" | "ghost" }>(
  function Button({ className = "", variant = "secondary", ...props }, ref) { return <button ref={ref} className={`pc-button pc-button--${variant} ${className}`} {...props} />; },
);
export function Input({ className = "", ...props }: InputHTMLAttributes<HTMLInputElement>) { return <input className={`pc-input ${className}`} {...props} />; }
export function Select({ className = "", ...props }: SelectHTMLAttributes<HTMLSelectElement>) { return <select className={`pc-input ${className}`} {...props} />; }
export function Badge({ tone, children }: { tone: "success" | "warning" | "danger" | "neutral"; children: ReactNode }) { return <span className={`pc-badge pc-badge--${tone}`}>{children}</span>; }
export const Dialog = DialogPrimitive.Root;
export function SheetContent({ title, description, closeLabel, children }: { title: string; description: string; closeLabel: string; children: ReactNode }) {
  return <DialogPrimitive.Portal><DialogPrimitive.Overlay className="pc-overlay" /><DialogPrimitive.Content className="pc-sheet">
    <header className="pc-sheet__header"><div><DialogPrimitive.Title>{title}</DialogPrimitive.Title><DialogPrimitive.Description>{description}</DialogPrimitive.Description></div><DialogPrimitive.Close className="pc-icon-button" aria-label={closeLabel}><X aria-hidden="true" size={18} /></DialogPrimitive.Close></header>
    <div className="pc-sheet__body">{children}</div>
  </DialogPrimitive.Content></DialogPrimitive.Portal>;
}
