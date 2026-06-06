"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Progress } from "@/components/ui/progress";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { compactHash, formatMetric, formatMetricValue } from "@/lib/format";
import type {
  ChunkingStrategy,
  EvalRun,
  QuestionRun,
  TraceDocument,
} from "@/lib/types";
import {
  Activity,
  BarChart3,
  Database,
  FileText,
  Trash2,
  UploadCloud,
} from "lucide-react";
import { useState } from "react";

const strategies: ChunkingStrategy[] = ["markdown", "fixed", "sentence"];

export function StrategyControl({
  value,
  onChange,
}: {
  value: ChunkingStrategy;
  onChange: (strategy: ChunkingStrategy) => void;
}) {
  return (
    <Tabs
      value={value}
      onValueChange={(next) => onChange(next as ChunkingStrategy)}
    >
      <TabsList>
        {strategies.map((strategy) => (
          <TabsTrigger key={strategy} value={strategy}>
            {strategy}
          </TabsTrigger>
        ))}
      </TabsList>
    </Tabs>
  );
}

export function StatusTile({
  kind,
  label,
  value,
}: {
  kind: "documents" | "chunks" | "evals" | "ready";
  label: string;
  value: string;
}) {
  const Icon =
    kind === "documents"
      ? Database
      : kind === "chunks"
        ? FileText
        : kind === "evals"
          ? BarChart3
          : Activity;
  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between space-y-0">
        <CardTitle>{label}</CardTitle>
        <Icon />
      </CardHeader>
      <CardContent>
        <p>{value}</p>
      </CardContent>
    </Card>
  );
}

export function DocumentsPanel({
  documents,
  isPending,
  onUpload,
  onDelete,
}: {
  documents: TraceDocument[];
  isPending: boolean;
  onUpload: (file: File) => void;
  onDelete: (id: string) => void;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Corpus</CardTitle>
        <CardDescription>Upload PDF, Markdown, or TXT files.</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <label className="grid gap-2">
          <span className="flex items-center gap-2">
            <UploadCloud />
            {isPending ? "Processing..." : "Upload document"}
          </span>
          <Input
            type="file"
            accept=".pdf,.md,.markdown,.txt,text/plain,text/markdown,application/pdf"
            onChange={(event) => {
              const file = event.target.files?.[0];
              if (file) onUpload(file);
              event.currentTarget.value = "";
            }}
          />
        </label>
        <div className="grid gap-3">
          {documents.length === 0 ? <p>No documents indexed yet.</p> : null}
          {documents.map((doc) => (
            <Card key={doc.id}>
              <CardHeader className="flex flex-row items-start justify-between gap-3 space-y-0">
                <div className="grid gap-1">
                  <CardTitle>{doc.fileName}</CardTitle>
                  <CardDescription>
                    {compactHash(doc.fileHash)} / {doc.chunkCount} chunks
                  </CardDescription>
                </div>
                <div className="flex items-center gap-2">
                  <Badge
                    variant={
                      doc.status === "failed"
                        ? "destructive"
                        : doc.status === "complete"
                          ? "default"
                          : "secondary"
                    }
                  >
                    {doc.status}
                  </Badge>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() => onDelete(doc.id)}
                    aria-label={`Delete ${doc.fileName}`}
                  >
                    <Trash2 />
                  </Button>
                </div>
              </CardHeader>
            </Card>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

export function QuestionPanel({
  run,
  isPending,
  onAsk,
}: {
  run?: QuestionRun;
  isPending: boolean;
  onAsk: (question: string) => void;
}) {
  const [question, setQuestion] = useState(
    "What are the strongest supported claims in this corpus?",
  );
  return (
    <Card>
      <CardHeader>
        <CardTitle>Ask with citations</CardTitle>
        <CardDescription>
          Answers include source chunks and latency.
        </CardDescription>
      </CardHeader>
      <CardContent className="grid gap-4">
        <form
          className="grid gap-3"
          onSubmit={(event) => {
            event.preventDefault();
            onAsk(question);
          }}
        >
          <Textarea
            value={question}
            onChange={(event) => setQuestion(event.target.value)}
          />
          <Button type="submit" disabled={isPending || question.trim() === ""}>
            Ask
          </Button>
        </form>
        {run ? (
          <AnswerBlock run={run} />
        ) : (
          <p>Ask a question to see cited evidence.</p>
        )}
      </CardContent>
    </Card>
  );
}

export function EvalPanel({
  runs,
  disabled,
  onRun,
}: {
  runs: EvalRun[];
  disabled: boolean;
  onRun: () => void;
}) {
  const latest = runs[0];
  return (
    <Card>
      <CardHeader>
        <CardTitle>Evaluation dashboard</CardTitle>
        <CardDescription>
          Measure retrieval, hallucination, faithfulness, and latency.
        </CardDescription>
      </CardHeader>
      <CardContent className="grid gap-4">
        <Button type="button" disabled={disabled} onClick={onRun}>
          Run dataset
        </Button>
        {latest ? (
          <MetricGrid run={latest} />
        ) : (
          <p>Run an eval after uploading at least one complete document.</p>
        )}
        <div className="grid gap-2">
          {runs.slice(0, 5).map((run) => (
            <div
              className="flex items-center justify-between gap-3"
              key={run.id}
            >
              <span>{run.strategy}</span>
              <Badge variant="outline">{run.status}</Badge>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

export function sumChunks(documents: TraceDocument[]) {
  return documents.reduce((sum, doc) => sum + doc.chunkCount, 0);
}

function AnswerBlock({ run }: { run: QuestionRun }) {
  return (
    <div className="grid gap-4">
      <Card>
        <CardHeader>
          <CardTitle>Answer</CardTitle>
          <CardDescription>
            {run.latency.totalMs} ms total / {run.latency.retrievalMs} ms
            retrieval / {run.latency.generationMs} ms generation
          </CardDescription>
        </CardHeader>
        <CardContent>
          <p>{run.answer}</p>
        </CardContent>
      </Card>
      <div className="grid gap-3">
        {run.citations.map((citation) => (
          <Card key={citation.chunkId}>
            <CardHeader>
              <CardTitle>{citation.fileName}</CardTitle>
              <CardDescription>
                {Math.round(citation.score * 100)}% match
              </CardDescription>
            </CardHeader>
            <CardContent>
              <p>{citation.text}</p>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}

function MetricGrid({ run }: { run: EvalRun }) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {run.metrics.map((metric) => (
        <Card key={metric.name}>
          <CardHeader>
            <CardTitle>{formatMetric(metric.name)}</CardTitle>
            <CardDescription>
              {formatMetricValue(metric.name, metric.value)}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Progress
              value={
                metric.name.includes("latency")
                  ? 55
                  : Math.min(100, metric.value * 100)
              }
            />
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
