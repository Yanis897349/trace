import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Trace | Local-first RAG evaluation",
  description:
    "A local-first RAG knowledge base with citations and evaluation.",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
