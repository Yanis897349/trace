import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Textarea } from "@/components/ui/textarea";
import { compactHash, formatMetric, formatMetricValue } from "@/lib/format";
import type { EvalRun, TraceDocument } from "@/lib/types";
import { useState } from "react";

type Props = {
  documents: TraceDocument[];
  runs: EvalRun[];
  busy: boolean;
  disabled: boolean;
  evaluating: boolean;
  onEvaluate: (id: string, reference: string) => void;
};

export function EvaluationPanel({
  documents,
  runs,
  busy,
  disabled,
  evaluating,
  onEvaluate,
}: Props) {
  const [chosen, setChosen] = useState("");
  const [reference, setReference] = useState("");
  const selected =
    documents.find((doc) => doc.id === chosen) ??
    (documents.length === 1 ? documents[0] : undefined);
  const latest = runs[0];
  return (
    <Card>
      <CardHeader>
        <CardTitle>Evaluation</CardTitle>
        <CardDescription>
          Run the current question against an expected source. Set Top K to
          choose how many passages to retrieve.
        </CardDescription>
      </CardHeader>
      <CardContent className="grid gap-5">
        <form
          className="grid min-w-0 gap-3"
          onSubmit={(event) => {
            event.preventDefault();
            if (!disabled && selected)
              onEvaluate(selected.id, reference.trim());
          }}
        >
          <label className="grid min-w-0 gap-1.5 text-sm font-medium">
            Expected source
            <select
              className="h-9 w-full min-w-0 rounded-md border bg-white px-2 font-normal"
              value={selected?.id ?? ""}
              disabled={busy || !documents.length}
              onChange={(event) => setChosen(event.target.value)}
            >
              <option value="" disabled>
                {documents.length ? "Choose a document" : "No indexed document"}
              </option>
              {documents.map((doc) => (
                <option key={doc.id} value={doc.id}>
                  {doc.fileName} · {compactHash(doc.fileHash)}
                </option>
              ))}
            </select>
          </label>
          <label className="grid gap-1.5 text-sm font-medium">
            Reference answer (optional)
            <Textarea
              value={reference}
              className="font-normal"
              rows={2}
              disabled={busy}
              onChange={(event) => setReference(event.target.value)}
            />
          </label>
          <Button
            variant="outline"
            type="submit"
            disabled={disabled || !selected}
          >
            {evaluating ? "Evaluating…" : "Run evaluation"}
          </Button>
        </form>
        {latest && (
          <section className="grid gap-3 border-t pt-4" aria-live="polite">
            <h3 className="text-sm font-medium">
              Latest run · {latest.strategy} · K = {latest.topK}
            </h3>
            <Metrics run={latest} />
            {runs.slice(1, 5).map((run) => (
              <details key={run.id} className="border-t pt-3">
                <summary className="cursor-pointer text-xs text-muted-foreground">
                  {new Date(run.createdAt).toLocaleString()} · {run.strategy} ·
                  K = {run.topK}
                </summary>
                <div className="mt-3">
                  <Metrics run={run} />
                </div>
              </details>
            ))}
          </section>
        )}
      </CardContent>
    </Card>
  );
}

function Metrics({ run }: { run: EvalRun }) {
  if (run.status !== "complete")
    return <p className="text-sm">Run status · {run.status}</p>;
  const fallback = run.metrics.find(
    (metric) => metric.name === "heuristic_fraction",
  )?.value;
  return (
    <div className="grid gap-3">
      <dl className="grid gap-2 text-sm">
        {run.metrics
          .filter((metric) => metric.name !== "heuristic_fraction")
          .map((metric) => (
            <div
              className="flex items-center justify-between gap-3"
              key={metric.name}
            >
              <dt className="text-muted-foreground">
                {formatMetric(metric.name)}
              </dt>
              <dd className="font-medium tabular-nums">
                {formatMetricValue(metric.name, metric.value)}
              </dd>
            </div>
          ))}
      </dl>
      {fallback !== undefined && (
        <p className="text-xs leading-relaxed text-muted-foreground">
          {fallback > 0
            ? `The judge was unavailable or returned an invalid score. Word overlap scored ${Math.round(fallback * 100)}% of answers.`
            : "The model judge scored all answers."}{" "}
          Scores below 55% are flagged.
        </p>
      )}
    </div>
  );
}
