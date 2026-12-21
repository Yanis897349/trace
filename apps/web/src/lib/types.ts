export type DocumentStatus = "queued" | "processing" | "complete" | "failed";
export type ChunkingStrategy = "fixed" | "markdown" | "sentence";

export type TraceDocument = {
  id: string;
  fileName: string;
  contentType: string;
  fileHash: string;
  status: DocumentStatus;
  errorMessage?: string;
  chunkCount: number;
  strategies: ChunkingStrategy[];
  createdAt: string;
  updatedAt: string;
};

export type Chunk = {
  id: string;
  documentId: string;
  strategy: ChunkingStrategy;
  ordinal: number;
  heading?: string;
  text: string;
  tokenCount: number;
  createdAt: string;
};

export type Citation = {
  chunkId: string;
  documentId: string;
  fileName: string;
  heading?: string;
  text: string;
  score: number;
};

export type LatencyBreakdown = {
  embeddingMs: number;
  retrievalMs: number;
  generationMs: number;
  totalMs: number;
};

export type QuestionRun = {
  id: string;
  question: string;
  answer: string;
  citations: Citation[];
  latency: LatencyBreakdown;
  createdAt: string;
};

export type EvalCase = {
  id?: string;
  question: string;
  referenceAnswer: string;
  expectedDocumentIds: string[];
  expectedChunkIds: string[];
};

export type EvalMetric = {
  name: string;
  value: number;
};

export type EvalRun = {
  id: string;
  datasetId: string;
  strategy: ChunkingStrategy;
  topK: number;
  status: string;
  metrics: EvalMetric[];
  cases?: { questionRun: QuestionRun }[];
  createdAt: string;
  completedAt?: string;
};
