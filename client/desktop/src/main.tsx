import { StrictMode } from "react";
import { App } from "@nagare-app/ui";
import { createRoot } from "react-dom/client";
import "./styles.css";
import "./bindings";

document.addEventListener("contextmenu", (event) => {
  event.preventDefault();
});

createRoot(document.getElementById("root") as HTMLElement).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
