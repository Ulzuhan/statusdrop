import { createRoot } from "react-dom/client";
import { PublicBoard } from "./public";
import { Admin } from "./admin";

const root = document.getElementById("app")!;
const snapshot = JSON.parse(root.dataset.snapshot!);
createRoot(root).render(
  snapshot.admin ? <Admin panel={snapshot} /> : <PublicBoard initial={snapshot} />,
);
delete root.dataset.snapshot;
