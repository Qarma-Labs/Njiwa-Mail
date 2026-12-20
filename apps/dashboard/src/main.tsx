import React from "react";
import { createRoot } from "react-dom/client";
import { App } from "./app/App";
import { prepareI18n } from "./features/i18n/i18n";
import "./styles.css";

async function boot() {
  await prepareI18n();
  createRoot(document.getElementById("root")!).render(
    <React.StrictMode>
      <App />
    </React.StrictMode>,
  );
}

void boot();
