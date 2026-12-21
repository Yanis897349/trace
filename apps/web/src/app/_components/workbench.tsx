"use client";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  askQuestion,
  createEvalDataset,
  deleteDocument,
  listDocuments,
  listEvalRuns,
  runEval,
  uploadDocument,
} from "@/lib/api";
import { countLabel } from "@/lib/format";
import type {
  ChunkingStrategy,
  EvalRun,
  QuestionRun,
  TraceDocument,
} from "@/lib/types";
import { RefreshCcw, ScanText } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import { CorpusPanel } from "./corpus-panel";
import { EvaluationPanel } from "./evaluation-panel";
import { QuestionPanel } from "./question-panel";

type Task = "loading" | "uploading" | "deleting" | "asking" | "evaluating";
const strategies: ChunkingStrategy[] = ["markdown", "fixed", "sentence"];

export function Workbench() {
  const [documents, setDocuments] = useState<TraceDocument[]>([]);
  const [evalRuns, setEvalRuns] = useState<EvalRun[]>([]);
  const [answer, setAnswer] = useState<QuestionRun>();
  const [error, setError] = useState<string>();
  const [pending, setPending] = useState<Task>();
  const [strategy, setStrategy] = useState<ChunkingStrategy>("markdown");
  const [topK, setTopK] = useState(5);
  const [question, setQuestion] = useState("");
  const refreshId = useRef(0);
  const taskId = useRef(0);

  const refresh = useCallback(async () => {
    const id = ++refreshId.current;
    const [docs, runs] = await Promise.all([listDocuments(), listEvalRuns()]);
    if (id !== refreshId.current) return;
    setDocuments(docs);
    setEvalRuns(runs);
    setAnswer((current) =>
      current?.citations.some(
        (source) => !docs.some((doc) => doc.id === source.documentId),
      )
        ? undefined
        : current,
    );
  }, []);

  const run = useCallback(
    async (task: Task, action: () => Promise<void>) => {
      const id = ++taskId.current;
      setPending(task);
      setError(undefined);
      try {
        await action();
      } catch (reason) {
        if (id !== taskId.current) return;
        setError(reason instanceof Error ? reason.message : "Request failed");
        // Failed indexing and evaluation can still leave a visible, retryable row.
        if (task === "uploading" || task === "evaluating")
          await refresh().catch(() => {});
      } finally {
        if (id === taskId.current) setPending(undefined);
      }
    },
    [refresh],
  );

  useEffect(() => {
    void run("loading", refresh);
  }, [run, refresh]);

  const ready = documents.filter((doc) => doc.strategies.includes(strategy));
  const chunks = documents.reduce((sum, doc) => sum + doc.chunkCount, 0);
  const busy = pending !== undefined;
  const query = { question: question.trim(), strategy, topK };
  const canAsk = !busy && ready.length > 0 && query.question.length > 0;

  function upload(file: File) {
    void run("uploading", async () => {
      await uploadDocument(file, strategy);
      setAnswer(undefined);
      await refresh();
    });
  }

  function remove(doc: TraceDocument) {
    if (
      !window.confirm(
        `Remove ${doc.fileName}, its chunks and vectors? Saved questions and evaluations will keep their excerpts.`,
      )
    )
      return;
    void run("deleting", async () => {
      await deleteDocument(doc.id);
      setAnswer(undefined);
      await refresh();
    });
  }

  function ask() {
    if (!canAsk) return;
    void run("asking", async () => {
      setAnswer(await askQuestion(query));
    });
  }

  function evaluate(documentId: string, referenceAnswer: string) {
    if (!canAsk || !ready.some((doc) => doc.id === documentId)) return;
    void run("evaluating", async () => {
      const dataset = await createEvalDataset({
        name: query.question.slice(0, 100),
        cases: [
          {
            question: query.question,
            referenceAnswer,
            expectedDocumentIds: [documentId],
            expectedChunkIds: [],
          },
        ],
      });
      const result = await runEval({ datasetId: dataset.id, topK, strategy });
      setAnswer(result.cases?.[0]?.questionRun);
      await refresh();
    });
  }

  return (
    <main className="mx-auto max-w-[1440px] px-4 py-6 sm:px-7 lg:py-10 xl:px-12">
      <header className="relative flex flex-col justify-between gap-6 border-b pb-6 lg:flex-row lg:items-center">
        <div>
          <h1 className="flex items-center gap-2.5 text-2xl font-semibold tracking-tight">
            <ScanText aria-hidden className="size-7 text-primary" />
            Trace
          </h1>
          <p className="mt-2 text-sm text-muted-foreground" aria-live="polite">
            {countLabel(documents.length, "document")} ·{" "}
            {countLabel(chunks, "chunk")} ·{" "}
            {countLabel(evalRuns.length, "evaluation")}
          </p>
        </div>
        <div className="flex flex-wrap items-end gap-3">
          <div className="grid gap-1.5">
            <span className="text-xs font-medium text-muted-foreground">
              Chunking strategy
            </span>
            <Tabs
              value={strategy}
              onValueChange={(next) => {
                setStrategy(next as ChunkingStrategy);
                setAnswer(undefined);
              }}
            >
              <TabsList
                aria-label="Chunking strategy"
                className="border bg-white"
              >
                {strategies.map((item) => (
                  <TabsTrigger
                    key={item}
                    value={item}
                    disabled={busy}
                    className="capitalize data-[state=active]:bg-primary data-[state=active]:text-white"
                  >
                    {item}
                  </TabsTrigger>
                ))}
              </TabsList>
            </Tabs>
          </div>
          <label className="grid gap-1.5 text-xs font-medium text-muted-foreground">
            Top K
            <select
              className="h-9 w-16 rounded-lg border bg-white px-2 text-sm text-foreground"
              disabled={busy}
              value={topK}
              onChange={(event) => {
                setTopK(Number(event.target.value));
                setAnswer(undefined);
              }}
            >
              {Array.from({ length: 12 }, (_, i) => (
                <option key={i} value={i + 1}>
                  {i + 1}
                </option>
              ))}
            </select>
          </label>
          <Button
            type="button"
            variant="outline"
            className="absolute right-0 top-0 shrink-0 bg-white lg:static"
            size="icon"
            disabled={busy}
            onClick={() => void run("loading", refresh)}
            aria-label="Refresh data"
          >
            <RefreshCcw
              className={
                pending === "loading" ? "motion-safe:animate-spin" : ""
              }
            />
          </Button>
        </div>
      </header>
      {error && (
        <Alert className="mt-5" variant="destructive">
          <AlertTitle>Trace API error</AlertTitle>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
      <div
        className="mt-6 grid items-start gap-5 lg:grid-cols-[minmax(0,0.95fr)_minmax(0,1.15fr)] xl:grid-cols-[minmax(0,0.9fr)_minmax(0,1.2fr)_minmax(0,1fr)]"
        aria-busy={busy}
      >
        <CorpusPanel
          documents={documents}
          strategy={strategy}
          busy={busy}
          uploading={pending === "uploading"}
          onUpload={upload}
          onDelete={remove}
        />
        <QuestionPanel
          question={question}
          onChange={setQuestion}
          answer={answer}
          strategy={strategy}
          ready={ready.length}
          disabled={!canAsk}
          busy={busy}
          asking={pending === "asking"}
          onAsk={ask}
        />
        <EvaluationPanel
          key={strategy}
          documents={ready}
          runs={evalRuns}
          busy={busy}
          disabled={!canAsk}
          evaluating={pending === "evaluating"}
          onEvaluate={evaluate}
        />
      </div>
    </main>
  );
}
