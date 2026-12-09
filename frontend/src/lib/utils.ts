import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export const KEY_ORDER = ["7", "8", "9", "4", "5", "6", "1", "2", "3"] as const;

export const ACCENTS = [
  "#8b5cf6", "#6366f1", "#3b82f6", "#14b8a6", "#22c55e",
  "#f59e0b", "#f97316", "#ef4444", "#ec4899", "#64748b",
];

export function errorMessage(e: unknown): string {
  if (typeof e === "string") return e;
  if (e instanceof Error) return e.message;
  return String(e);
}

export function uid(): string {
  return Math.random().toString(16).slice(2, 10) + Date.now().toString(16).slice(-4);
}
