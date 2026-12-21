import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Textarea } from "@/components/ui/textarea";
import { countLabel } from "@/lib/format";
import type { ChunkingStrategy, QuestionRun } from "@/lib/types";
import { ArrowUpRight } from "lucide-react";

type Props = {
  question: string;
  onChange: (value: string) => void;
  answer?: QuestionRun;
  strategy: ChunkingStrategy;
  ready: number;
  disabled: boolean;
  busy: boolean;
  asking: boolean;
  onAsk: () => void;
};

export function QuestionPanel({
  question,
  onChange,
  answer,
  strategy,
  ready,
  disabled,
  busy,
  asking,
  onAsk,
}: Props) {
  const name = strategy === "markdown" ? "Markdown" : strategy;
  return (
    <Card>
      <CardHeader>
        <CardTitle>Ask with citations</CardTitle>
        <CardDescription>
          {ready > 0
            ? `${countLabel(ready, "document")} indexed with ${name} chunks.`
            : `Upload a file with the ${name} strategy to ask a question.`}
        </CardDescription>
      </CardHeader>
      <CardContent className="grid gap-5">
        <form
          className="grid gap-3"
          onSubmit={(event) => {
            event.preventDefault();
            onAsk();
          }}
        >
          <Textarea
            disabled={busy}
            aria-label="Question"
            rows={4}
            value={question}
            placeholder="What would you like to know?"
            onChange={(event) => onChange(event.target.value)}
          />
          <Button type="submit" disabled={disabled}>
            {asking ? "Asking…" : "Ask"}
            <ArrowUpRight aria-hidden />
          </Button>
        </form>
        {answer && <Answer run={answer} />}
      </CardContent>
    </Card>
  );
}

function Answer({ run }: { run: QuestionRun }) {
  return (
    <section
      className="grid min-w-0 gap-4 border-t pt-4 [overflow-wrap:anywhere]"
      aria-live="polite"
    >
      <div>
        <h3 className="text-sm font-medium">{run.question}</h3>
        <p className="mt-2 whitespace-pre-wrap">{run.answer}</p>
        <p className="mt-2 text-xs text-muted-foreground">
          {run.latency.totalMs} ms total · {run.latency.retrievalMs} ms
          retrieval · {run.latency.generationMs} ms generation
        </p>
      </div>
      {run.citations.length > 0 && (
        <div>
          <h3 className="text-sm font-medium">Retrieved passages</h3>
          <ol className="mt-3 grid gap-3">
            {run.citations.map((source, index) => (
              <li
                key={source.chunkId}
                className="min-w-0 rounded-lg bg-primary/5 p-3 text-sm"
              >
                <p className="font-medium text-primary">
                  [{index + 1}] {source.fileName}
                  {source.heading && ` · ${source.heading}`}
                </p>
                <p className="mt-1.5 leading-relaxed">{source.text}</p>
                <p className="mt-2 text-xs text-muted-foreground">
                  Cosine similarity {source.score.toFixed(3)}
                </p>
              </li>
            ))}
          </ol>
        </div>
      )}
    </section>
  );
}
