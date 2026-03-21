import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./index.css";
import App from "./App.tsx";
import { BrowserRouter } from "react-router";
import TanstackQueyProvider from "./providers/tanstack-provider.tsx";
import {Toaster} from "sonner"

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <BrowserRouter>
      <TanstackQueyProvider>
        <App />
        <Toaster/>
      </TanstackQueyProvider>
    </BrowserRouter>
  </StrictMode>,
);
