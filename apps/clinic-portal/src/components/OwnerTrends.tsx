// The service month by month for the owner's side (G-088): how many clinics and
// patients, how many trained, how many kept training from one month to the next,
// and what was invoiced and collected. Each chart appears only when it has figures
// for this person (support staff see no revenue, billing staff no patient counts).
import { useEffect, useState } from "react";
import { Bar, BarChart, CartesianGrid, Legend, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { launchApi } from "../api/launch";
import { AXIS, C } from "../lib/chart";
import type { MonthTrend, Session } from "../api/types";

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
/** "2026-12" → "Dec 26". */
export function monthLabel(m: string): string {
  const [y, mm] = m.split("-");
  return `${MONTHS[Number(mm) - 1]} ${y.slice(2)}`;
}
/** Share of last month's active patients who trained again, or null without a base. */
export function retention(t: MonthTrend): number | null {
  return t.last_month_active > 0 ? Math.round((100 * t.retained) / t.last_month_active) : null;
}
const lakh = (paise: number) => Math.round(paise / 100) / 100000;

export function OwnerTrends({ session }: { session: Session }) {
  const [rows, setRows] = useState<MonthTrend[] | null>(null);
  const [err, setErr] = useState("");
  useEffect(() => {
    launchApi.trends(session, 12).then(setRows).catch((e) => setErr(String(e.message ?? e)));
  }, [session]);
  if (err) return <div className="card msg err" role="alert">Trends could not be loaded: {err}</div>;
  if (!rows) return null;
  const data = rows.map((t) => ({ ...t, label: monthLabel(t.month), retention: retention(t),
    invoiced: lakh(t.invoiced_paise), collected: lakh(t.collected_paise) }));
  const patientsShown = rows.some((t) => t.patients > 0);
  const moneyShown = rows.some((t) => t.invoiced_paise > 0 || t.collected_paise > 0);
  if (!patientsShown && !moneyShown) return null;
  const last = rows[rows.length - 1];
  const ret = retention(last);
  return (
    <section className="card" style={{ marginBottom: 16 }} aria-labelledby="trends-h">
      <h2 id="trends-h">The last 12 months</h2>
      <div className="sub" style={{ marginBottom: 10 }}>
        {patientsShown && <>{last.patients} patients in {last.clinics} {last.clinics === 1 ? "clinic" : "clinics"}; {last.active} trained this month
          {ret !== null && <>, {ret}% of last month's kept going</>}. </>}
        Months are calendar months in India time.
      </div>
      <div className="trend-grid">
        {patientsShown && <figure className="trend">
          <figcaption>Growth: patients and clinics</figcaption>
          <ResponsiveContainer width="100%" height={220}>
            <LineChart data={data} margin={{ top: 8, right: 12, bottom: 0, left: -12 }}>
              <CartesianGrid stroke={C.line} vertical={false} />
              <XAxis dataKey="label" tick={AXIS} interval="preserveStartEnd" />
              <YAxis yAxisId="p" allowDecimals={false} tick={AXIS} />
              <YAxis yAxisId="c" orientation="right" allowDecimals={false} tick={AXIS} />
              <Tooltip />
              <Legend wrapperStyle={{ fontSize: 13 }} />
              <Line yAxisId="p" type="monotone" dataKey="patients" name="Patients" stroke={C.teal} strokeWidth={2} dot={false} />
              <Line yAxisId="c" type="stepAfter" dataKey="clinics" name="Clinics (right)" stroke={C.turmeric} strokeWidth={2} dot={false} />
            </LineChart>
          </ResponsiveContainer>
        </figure>}
        {patientsShown && <figure className="trend">
          <figcaption>Each month: who trained, who kept going, who withdrew</figcaption>
          <ResponsiveContainer width="100%" height={220}>
            <BarChart data={data} margin={{ top: 8, right: 12, bottom: 0, left: -12 }}>
              <CartesianGrid stroke={C.line} vertical={false} />
              <XAxis dataKey="label" tick={AXIS} interval="preserveStartEnd" />
              <YAxis allowDecimals={false} tick={AXIS} />
              <Tooltip />
              <Legend wrapperStyle={{ fontSize: 13 }} />
              <Bar dataKey="active" name="Trained" fill={C.teal} />
              <Bar dataKey="retained" name="Kept going from last month" fill={C.tealSoft} />
              <Bar dataKey="withdrawn" name="Withdrew" fill={C.slate} />
            </BarChart>
          </ResponsiveContainer>
        </figure>}
        {moneyShown && <figure className="trend">
          <figcaption>Revenue (₹ lakh, with GST): invoiced and collected</figcaption>
          <ResponsiveContainer width="100%" height={220}>
            <BarChart data={data} margin={{ top: 8, right: 12, bottom: 0, left: -12 }}>
              <CartesianGrid stroke={C.line} vertical={false} />
              <XAxis dataKey="label" tick={AXIS} interval="preserveStartEnd" />
              <YAxis tick={AXIS} />
              <Tooltip formatter={(v: number) => `₹${v.toFixed(2)} lakh`} />
              <Legend wrapperStyle={{ fontSize: 13 }} />
              <Bar dataKey="invoiced" name="Invoiced" fill={C.turmeric} />
              <Bar dataKey="collected" name="Collected" fill={C.teal} />
            </BarChart>
          </ResponsiveContainer>
        </figure>}
      </div>
    </section>
  );
}
