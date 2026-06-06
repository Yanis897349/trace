import { describe, expect, it } from "vitest";
import { compactHash, formatMetric, formatMetricValue } from "./format";

describe("format helpers", () => {
  it("formats metric labels and values", () => {
    expect(formatMetric("retrieval_precision_at_k")).toBe(
      "Retrieval Precision At K",
    );
    expect(formatMetricValue("hallucination_rate", 0.125)).toBe("13%");
    expect(formatMetricValue("average_latency_ms", 142.4)).toBe("142 ms");
  });

  it("compacts hashes", () => {
    expect(compactHash("123456abcdef7890")).toBe("123456...ef7890");
  });
});
