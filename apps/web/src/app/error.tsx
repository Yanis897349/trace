"use client";

import { Button } from "@/components/ui/button";

export default function Error({
  error,
  reset,
}: {
  error: Error;
  reset: () => void;
}) {
  return (
    <main className="mx-auto grid min-h-screen max-w-7xl place-items-center gap-4 p-6">
      <p>{error.message}</p>
      <Button type="button" onClick={reset}>
        Retry
      </Button>
    </main>
  );
}
