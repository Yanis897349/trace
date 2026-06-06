export function formatMetric(name: string): string {
  return name
    .split("_")
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

export function formatMetricValue(name: string, value: number): string {
  if (name.includes("latency")) {
    return `${Math.round(value)} ms`;
  }
  return `${Math.round(value * 100)}%`;
}

export function compactHash(hash: string): string {
  return hash.length <= 12 ? hash : `${hash.slice(0, 6)}...${hash.slice(-6)}`;
}
