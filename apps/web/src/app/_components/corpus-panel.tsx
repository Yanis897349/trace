import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { compactHash, countLabel } from "@/lib/format";
import type { ChunkingStrategy, TraceDocument } from "@/lib/types";
import { FileText, Trash2, UploadCloud } from "lucide-react";

type Props = {
  documents: TraceDocument[];
  strategy: ChunkingStrategy;
  busy: boolean;
  uploading: boolean;
  onUpload: (file: File) => void;
  onDelete: (doc: TraceDocument) => void;
};

export function CorpusPanel({
  documents,
  strategy,
  busy,
  uploading,
  onUpload,
  onDelete,
}: Props) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Corpus</CardTitle>
        <CardDescription>
          Add Markdown, plain text or a text-based PDF.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <label className="flex min-h-20 cursor-pointer items-center justify-center gap-2 rounded-lg border border-dashed border-primary/40 bg-primary/5 p-3 text-sm font-medium text-primary focus-within:ring-2 focus-within:ring-ring hover:bg-primary/10 has-[:disabled]:cursor-wait">
          <UploadCloud aria-hidden className="size-5" />
          {uploading ? "Indexing document…" : "Upload document"}
          <input
            className="sr-only"
            type="file"
            accept=".pdf,.md,.markdown,.txt"
            disabled={busy}
            onChange={(event) => {
              const file = event.target.files?.[0];
              if (file) onUpload(file);
              event.currentTarget.value = "";
            }}
          />
        </label>
        {documents.length === 0 ? (
          <p className="mt-5 text-sm text-muted-foreground">
            No documents indexed yet.
          </p>
        ) : (
          <ul className="mt-3 divide-y">
            {documents.map((doc) => (
              <li
                key={doc.id}
                className="flex items-start gap-2.5 py-4 last:pb-0"
              >
                <FileText
                  aria-hidden
                  className="mt-1 size-4 shrink-0 text-muted-foreground"
                />
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium [overflow-wrap:anywhere]">
                    {doc.fileName}
                  </p>
                  <p className="mt-1 text-xs text-muted-foreground">
                    {countLabel(doc.chunkCount, "chunk")} ·{" "}
                    <span title={doc.fileHash}>
                      {compactHash(doc.fileHash)}
                    </span>
                  </p>
                  <div className="mt-2 flex flex-wrap gap-1">
                    {doc.strategies.map((item) => (
                      <span
                        key={item}
                        className={`rounded px-1.5 py-0.5 text-xs capitalize ${item === strategy ? "bg-primary/10 text-primary" : "bg-muted text-muted-foreground"}`}
                      >
                        {item}
                      </span>
                    ))}
                    {doc.status !== "complete" && (
                      <span className="text-xs capitalize">{doc.status}</span>
                    )}
                  </div>
                  {doc.errorMessage && (
                    <p className="mt-1 text-xs text-destructive [overflow-wrap:anywhere]">
                      {doc.errorMessage}
                    </p>
                  )}
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className="shrink-0 text-muted-foreground hover:text-destructive"
                  onClick={() => onDelete(doc)}
                  disabled={busy}
                  aria-label={`Delete ${doc.fileName}`}
                >
                  <Trash2 />
                </Button>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
