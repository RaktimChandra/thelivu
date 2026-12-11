import React from "react";
import ReactDOM from "react-dom/client";
import { HashRouter } from "react-router";
import "@fontsource/mukta/400.css";
import "@fontsource/mukta/600.css";
import "@fontsource/baloo-2/600.css";
import "./styles.css";
import App from "./App";
import ErrorBoundary from "./components/ErrorBoundary";
import { installErrorReporting } from "./lib/errorReport";

// index.html has already told users of a too-old browser to update it: leave that message in place.
if (!(window as { __thelivuUnsupported?: boolean }).__thelivuUnsupported) {
  installErrorReporting();
  ReactDOM.createRoot(document.getElementById("root")!).render(
    <React.StrictMode>
      <ErrorBoundary>
        <HashRouter>
          <App />
        </HashRouter>
      </ErrorBoundary>
    </React.StrictMode>,
  );
}
