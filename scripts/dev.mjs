import { spawn } from "node:child_process";

const child = spawn(
  "pnpm",
  ["--parallel", "--filter", "@trace/api", "--filter", "@trace/web", "dev"],
  { stdio: "inherit", shell: process.platform === "win32" },
);

for (const signal of ["SIGINT", "SIGTERM"]) {
  process.once(signal, () => child.kill(signal));
}
child.on("exit", (code) => {
  process.exitCode = code ?? 1;
});
