"use client";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  askQuestion,
  createEvalDataset,
  deleteDocument,
  listDocuments,
  listEvalRuns,
  runEval,
  uploadDocument,
} from "@/lib/api";
import type {
  ChunkingStrategy,
  EvalRun,
  QuestionRun,
  TraceDocument,
} from "@/lib/types";
import { RefreshCcw } from "lucide-react";
import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  useTransition,
} from "react";
import {
  DocumentsPanel,
  EvalPanel,
  QuestionPanel,
  StatusTile,
  StrategyControl,
  sumChunks,
} from "./workbench-panels";

type LoadState = {
  documents: TraceDocument[];
  evalRuns: EvalRun[];
  questionRun?: QuestionRun;
  error?: string;
};

export function Workbench() {
  const [state, setState] = useState<LoadState>({
    documents: [],
    evalRuns: [],
  });
  const [strategy, setStrategy] = useState<ChunkingStrategy>("markdown");
  const [topK, setTopK] = useState(5);
  const [isPending, startTransition] = useTransition();

  const refresh = useCallback(async () => {
    try {
      const [documents, evalRuns] = await Promise.all([
        listDocuments(),
        listEvalRuns(),
      ]);
      setState((current) => ({
        ...current,
        documents,
        evalRuns,
        error: undefined,
      }));
    } catch (error) {
      setState((current) => ({
        ...current,
        error: error instanceof Error ? error.message : "Unable to load Trace",
      }));
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const completeDocuments = useMemo(
    () => state.documents.filter((doc) => doc.status === "complete"),
    [state.documents],
  );

  function handleUpload(file: File) {
    startTransition(async () => {
      try {
        await uploadDocument(file, strategy);
        await refresh();
      } catch (error) {
        setState((current) => ({
          ...current,
          error: error instanceof Error ? error.message : "Upload failed",
        }));
      }
    });
  }

  function handleAsk(question: string) {
    startTransition(async () => {
      try {
        const questionRun = await askQuestion({ question, topK, strategy });
        setState((current) => ({ ...current, questionRun, error: undefined }));
      } catch (error) {
        setState((current) => ({
          ...current,
          error: error instanceof Error ? error.message : "Question failed",
        }));
      }
    });
  }

  function handleRunEval() {
    startTransition(async () => {
      try {
        const dataset = await createEvalDataset({
          name: "Portfolio smoke dataset",
          cases: completeDocuments.slice(0, 3).map((doc) => ({
            question: `What does ${doc.fileName} say that is useful for retrieval?`,
            referenceAnswer:
              "The answer should be grounded in the uploaded document.",
            expectedDocumentIds: [doc.id],
            expectedChunkIds: [],
          })),
        });
        await runEval({ datasetId: dataset.id, topK, strategy });
        await refresh();
      } catch (error) {
        setState((current) => ({
          ...current,
          error: error instanceof Error ? error.message : "Eval failed",
        }));
      }
    });
  }

  function handleDelete(id: string) {
    startTransition(async () => {
      try {
        await deleteDocument(id);
        await refresh();
      } catch (error) {
        setState((current) => ({
          ...current,
          error: error instanceof Error ? error.message : "Delete failed",
        }));
      }
    });
  }

  return (
    <main className="mx-auto flex min-h-screen max-w-7xl flex-col gap-6 p-6">
      <header className="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
        <div>
          <h1>Trace</h1>
        </div>
        <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
          <StrategyControl value={strategy} onChange={setStrategy} />
          <Input
            aria-label="Top K"
            min={1}
            max={12}
            type="number"
            value={topK}
            onChange={(event) => setTopK(Number(event.target.value))}
          />
          <Button
            type="button"
            variant="outline"
            size="icon"
            onClick={refresh}
            aria-label="Refresh data"
            title="Refresh data"
          >
            <RefreshCcw />
          </Button>
        </div>
      </header>

      {state.error ? (
        <Alert variant="destructive">
          <AlertTitle>Trace API error</AlertTitle>
          <AlertDescription>{state.error}</AlertDescription>
        </Alert>
      ) : null}

      <section className="grid gap-4 md:grid-cols-4" aria-label="Trace status">
        <StatusTile
          kind="documents"
          label="Documents"
          value={state.documents.length.toString()}
        />
        <StatusTile
          kind="chunks"
          label="Chunks"
          value={sumChunks(state.documents).toString()}
        />
        <StatusTile
          kind="evals"
          label="Eval runs"
          value={state.evalRuns.length.toString()}
        />
        <StatusTile
          kind="ready"
          label="Ready docs"
          value={completeDocuments.length.toString()}
        />
      </section>

      <section className="grid gap-4 xl:grid-cols-[0.85fr_1.15fr_1fr]">
        <DocumentsPanel
          documents={state.documents}
          isPending={isPending}
          onUpload={handleUpload}
          onDelete={handleDelete}
        />
        <QuestionPanel
          run={state.questionRun}
          isPending={isPending}
          onAsk={handleAsk}
        />
        <EvalPanel
          runs={state.evalRuns}
          disabled={completeDocuments.length === 0 || isPending}
          onRun={handleRunEval}
        />
      </section>
    </main>
  );
}
