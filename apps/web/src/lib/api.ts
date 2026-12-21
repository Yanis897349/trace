import type {
  ChunkingStrategy,
  EvalCase,
  EvalRun,
  QuestionRun,
  TraceDocument,
} from "./types";

const API_BASE =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://127.0.0.1:8080";

export async function listDocuments(): Promise<TraceDocument[]> {
  const data = await request<{ documents: TraceDocument[] }>("/api/documents");
  return data.documents;
}

export async function uploadDocument(
  file: File,
  strategy: ChunkingStrategy,
): Promise<TraceDocument> {
  const form = new FormData();
  form.set("file", file);
  form.set("strategy", strategy);
  return request<TraceDocument>("/api/documents", {
    method: "POST",
    body: form,
  });
}

export async function deleteDocument(id: string): Promise<void> {
  await request<void>(`/api/documents/${id}`, { method: "DELETE" });
}

export async function askQuestion(input: {
  question: string;
  topK: number;
  strategy: ChunkingStrategy;
}): Promise<QuestionRun> {
  return request<QuestionRun>("/api/questions", {
    method: "POST",
    body: JSON.stringify(input),
    headers: { "Content-Type": "application/json" },
  });
}

export async function createEvalDataset(input: {
  name: string;
  cases: EvalCase[];
}): Promise<{ id: string }> {
  return request<{ id: string }>("/api/evals/datasets", {
    method: "POST",
    body: JSON.stringify(input),
    headers: { "Content-Type": "application/json" },
  });
}

export async function runEval(input: {
  datasetId: string;
  topK: number;
  strategy: ChunkingStrategy;
}): Promise<EvalRun> {
  return request<EvalRun>("/api/evals/runs", {
    method: "POST",
    body: JSON.stringify(input),
    headers: { "Content-Type": "application/json" },
  });
}

export async function listEvalRuns(): Promise<EvalRun[]> {
  const data = await request<{ runs: EvalRun[] }>("/api/evals/runs");
  return data.runs;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    cache: "no-store",
  });
  if (!res.ok) {
    let message = `${res.status} ${res.statusText}`;
    try {
      const payload = (await res.json()) as { error?: string };
      message = payload.error ?? message;
    } catch {
      // Keep the HTTP status if the API returned a non-JSON error.
    }
    throw new Error(message);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return (await res.json()) as T;
}
