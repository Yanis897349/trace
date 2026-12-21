import { describe, expect, it } from "vitest";
import {
  countLabel,
  compactHash,
  formatMetric,
  formatMetricValue,
} from "./format";

describe("format helpers", () => {
  it("formats metric labels and values", () => {
    expect(formatMetric("retrieval_precision_at_k")).toBe("Precision at K");
    expect(formatMetricValue("hallucination_rate", 0.125)).toBe("13%");
    expect(formatMetricValue("average_latency_ms", 142.4)).toBe("142 ms");
  });

  it("distinguishes one chunk from a batch", () => {
    expect(countLabel(1, "chunk")).toBe("1 chunk");
    expect(countLabel(2, "chunk")).toBe("2 chunks");
  });

  it("compacts hashes", () => {
    expect(compactHash("123456abcdef7890")).toBe("123456...ef7890");
  });
});
