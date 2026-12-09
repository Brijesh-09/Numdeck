import "@testing-library/jest-dom/vitest";

// jsdom lacks ResizeObserver (used by Radix slider).
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
} as unknown as typeof ResizeObserver;
