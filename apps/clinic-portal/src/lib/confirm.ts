// In-page confirmation dialog (instead of window.confirm, which some hosts block
// and which reads as a system warning). Resolves true for the action button.
export function confirmAction(text: string, action = "Confirm"): Promise<boolean> {
  return new Promise((resolve) => {
    const back = document.createElement("div");
    back.className = "confirm-back";
    const box = document.createElement("div");
    box.className = "confirm-box card";
    box.setAttribute("role", "alertdialog");
    box.setAttribute("aria-modal", "true");
    const p = document.createElement("p");
    p.textContent = text;
    p.id = "confirm-text";
    box.setAttribute("aria-describedby", "confirm-text");
    const row = document.createElement("div");
    row.className = "row-btns";
    const ok = document.createElement("button");
    ok.className = "btn";
    ok.textContent = action;
    const cancel = document.createElement("button");
    cancel.className = "btn ghost";
    cancel.textContent = "Cancel";
    row.append(ok, cancel);
    box.append(p, row);
    back.append(box);
    const done = (v: boolean) => {
      document.removeEventListener("keydown", onKey);
      back.remove();
      resolve(v);
    };
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") done(false); };
    ok.onclick = () => done(true);
    cancel.onclick = () => done(false);
    back.onclick = (e) => { if (e.target === back) done(false); };
    document.addEventListener("keydown", onKey);
    document.body.append(back);
    cancel.focus();
  });
}
