import { build } from "esbuild";
await build({
  entryPoints: ["src/main.tsx"],
  bundle: true,
  format: "esm",
  target: "es2022",
  jsx: "automatic",
  minify: true,
  legalComments: "eof",
  outfile: "../internal/handlers/assets/ui/app.js",
  logLevel: "info",
});
