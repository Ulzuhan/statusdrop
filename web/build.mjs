import { build } from "esbuild";
await build({
  entryPoints: {app:"src/main.tsx",spaces:"src/spaces/main.jsx"},
  bundle: true,
  loader: {".css":"text"},
  format: "esm",
  target: "es2022",
  jsx: "automatic",
  minify: true,
  legalComments: "eof",
  outdir: "../internal/handlers/assets/ui",
  logLevel: "info",
});
