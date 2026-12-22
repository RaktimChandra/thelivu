import { MODULES } from "../api/modules.generated";

/** Where the patient was in the app, in words: the app sends "home", "rest" or
 *  "game:<module id>"; the server's own alerts already carry a sentence. */
export function alertWhere(context: string): string {
  if (!context) return "–";
  if (context === "home") return "Home screen";
  if (context === "rest") return "Break between games";
  if (context.startsWith("game:")) {
    const id = context.slice(5);
    return `During "${MODULES[id]?.name ?? id}"`;
  }
  return context;
}
