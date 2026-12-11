// If a page crashes, show a calm message and a way back instead of a blank
// screen, and report the error (GAP G-083).
import { Component, type ReactNode } from "react";
import { reportError } from "../lib/errorReport";

export default class ErrorBoundary extends Component<{ children: ReactNode }, { broken: boolean }> {
  state = { broken: false };

  static getDerivedStateFromError() {
    return { broken: true };
  }

  componentDidCatch(error: unknown) {
    reportError(error);
  }

  render() {
    if (!this.state.broken) return this.props.children;
    return (
      <div className="login"><div className="card" role="alert" style={{ maxWidth: 460 }}>
        <h1>Something went wrong on this page</h1>
        <p>The problem has been reported. Nothing you saved earlier is lost.</p>
        <p className="sub">Reload the page to carry on. If it happens again, tell Thelivu support what you were doing.</p>
        <button className="btn" onClick={() => window.location.reload()}>Reload</button>
      </div></div>
    );
  }
}
