export function formatMetric(name: string): string {
  const labels: Record<string, string> = {
    retrieval_precision_at_k: "Precision at K",
    answer_faithfulness: "Faithfulness",
    hallucination_rate: "Flagged answers",
    abstention_rate: "Abstentions",
    average_latency_ms: "Mean latency",
    heuristic_fraction: "Word overlap",
  };
  return (
    labels[name] ??
    name
      .split("_")
      .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
      .join(" ")
  );
}

export function formatMetricValue(name: string, value: number): string {
  if (name.includes("latency")) {
    return `${Math.round(value)} ms`;
  }
  return `${Math.round(value * 100)}%`;
}

export function countLabel(count: number, noun: string) {
  return String(count) + " " + noun + (count === 1 ? "" : "s");
}

export function compactHash(hash: string): string {
  return hash.length <= 12 ? hash : `${hash.slice(0, 6)}...${hash.slice(-6)}`;
}
