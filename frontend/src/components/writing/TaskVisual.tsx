import type { Visual } from "@/lib/types";

// Mid-tone hues that hold contrast on both the light and dark surface,
// distinguishable without relying on red/green alone.
const PALETTE = ["#3f6fd8", "#d9822b", "#2a9d78", "#c8466b", "#8a63d2", "#7a8796", "#c2a01e"];

/** Renders a Task 1 visual the way the paper prints it: plain, labelled. */
export function TaskVisual({ v }: { v: Visual }) {
  return (
    <figure className="rounded-xl border border-line bg-surface p-4">
      <figcaption className="mb-3 text-center text-[13px] font-semibold">
        {v.title}
      </figcaption>
      {v.kind === "line" && <LineChart v={v} />}
      {v.kind === "bar" && <BarChart v={v} />}
      {v.kind === "pie" && <PieCharts v={v} />}
      {v.kind === "table" && <DataTable v={v} />}
      {v.kind === "process" && <Process v={v} />}
    </figure>
  );
}

// ── Shared chart frame ─────────────────────────────────────────────────

const W = 640;
const H = 300;
const PAD = { top: 12, right: 16, bottom: 34, left: 46 };
const PW = W - PAD.left - PAD.right;
const PH = H - PAD.top - PAD.bottom;

function niceMax(max: number) {
  if (max <= 0) return 1;
  const pow = 10 ** Math.floor(Math.log10(max));
  const steps = [1, 2, 2.5, 5, 10];
  for (const s of steps) {
    const m = s * pow;
    if (m >= max) return m;
  }
  return 10 * pow;
}

function Axes({ max, label }: { max: number; label?: string }) {
  const ticks = Array.from({ length: 6 }, (_, i) => (max / 5) * i);
  return (
    <g className="text-muted" fontSize="11">
      {ticks.map((t) => {
        const y = PAD.top + PH - (t / max) * PH;
        return (
          <g key={t}>
            <line x1={PAD.left} x2={W - PAD.right} y1={y} y2={y} stroke="currentColor" strokeOpacity={0.18} />
            <text x={PAD.left - 8} y={y + 4} textAnchor="end" fill="currentColor">
              {Number.isInteger(t) ? t : t.toFixed(1)}
            </text>
          </g>
        );
      })}
      {label && (
        <text
          transform={`translate(11 ${PAD.top + PH / 2}) rotate(-90)`}
          textAnchor="middle"
          fill="currentColor"
          fontSize="11"
        >
          {label}
        </text>
      )}
    </g>
  );
}

function Legend({ names }: { names: string[] }) {
  return (
    <ul className="mb-2 flex flex-wrap justify-center gap-x-4 gap-y-1 text-xs">
      {names.map((n, i) => (
        <li key={n} className="flex items-center gap-1.5">
          <span className="size-2.5 rounded-sm" style={{ background: PALETTE[i % PALETTE.length] }} />
          {n}
        </li>
      ))}
    </ul>
  );
}

// ── Line ───────────────────────────────────────────────────────────────

function LineChart({ v }: { v: Visual }) {
  const cats = v.categories ?? [];
  const series = v.series ?? [];
  const max = niceMax(Math.max(...series.flatMap((s) => s.values)));
  const x = (i: number) => PAD.left + (cats.length === 1 ? PW / 2 : (i / (cats.length - 1)) * PW);
  const y = (val: number) => PAD.top + PH - (val / max) * PH;

  return (
    <>
      <Legend names={series.map((s) => s.name)} />
      <svg viewBox={`0 0 ${W} ${H}`} className="w-full" role="img" aria-label={v.title}>
        <Axes max={max} label={v.yLabel} />
        {cats.map((c, i) => (
          <text key={c} x={x(i)} y={H - 12} textAnchor="middle" fontSize="11" className="fill-muted">
            {c}
          </text>
        ))}
        {series.map((s, si) => {
          const color = PALETTE[si % PALETTE.length];
          return (
            <g key={s.name}>
              <polyline
                points={s.values.map((val, i) => `${x(i)},${y(val)}`).join(" ")}
                fill="none"
                stroke={color}
                strokeWidth={2.25}
                strokeLinejoin="round"
              />
              {s.values.map((val, i) => (
                <circle key={i} cx={x(i)} cy={y(val)} r={3.5} fill={color}>
                  <title>{`${s.name}, ${cats[i]}: ${val}${v.unit === "%" ? "%" : ""}`}</title>
                </circle>
              ))}
            </g>
          );
        })}
      </svg>
    </>
  );
}

// ── Bar ────────────────────────────────────────────────────────────────

function BarChart({ v }: { v: Visual }) {
  const cats = v.categories ?? [];
  const series = v.series ?? [];
  const max = niceMax(Math.max(...series.flatMap((s) => s.values)));
  const band = PW / cats.length;
  const inner = band * 0.72;
  const bw = inner / series.length;

  return (
    <>
      <Legend names={series.map((s) => s.name)} />
      <svg viewBox={`0 0 ${W} ${H}`} className="w-full" role="img" aria-label={v.title}>
        <Axes max={max} label={v.yLabel} />
        {cats.map((c, ci) => {
          const x0 = PAD.left + ci * band + (band - inner) / 2;
          return (
            <g key={c}>
              {series.map((s, si) => {
                const val = s.values[ci];
                const h = (val / max) * PH;
                return (
                  <rect
                    key={s.name}
                    x={x0 + si * bw + 1}
                    y={PAD.top + PH - h}
                    width={Math.max(bw - 2, 1)}
                    height={h}
                    rx={2}
                    fill={PALETTE[si % PALETTE.length]}
                  >
                    <title>{`${s.name}, ${c}: ${val}`}</title>
                  </rect>
                );
              })}
              <text
                x={PAD.left + ci * band + band / 2}
                y={H - 12}
                textAnchor="middle"
                fontSize="11"
                className="fill-muted"
              >
                {c}
              </text>
            </g>
          );
        })}
      </svg>
    </>
  );
}

// ── Pie ────────────────────────────────────────────────────────────────

function arc(cx: number, cy: number, r: number, a0: number, a1: number) {
  const p = (a: number) => [cx + r * Math.sin(a), cy - r * Math.cos(a)];
  const [x0, y0] = p(a0);
  const [x1, y1] = p(a1);
  const large = a1 - a0 > Math.PI ? 1 : 0;
  return `M${cx},${cy} L${x0},${y0} A${r},${r} 0 ${large} 1 ${x1},${y1} Z`;
}

function PieCharts({ v }: { v: Visual }) {
  const pies = v.pies ?? [];
  const names = pies[0]?.slices.map((s) => s.name) ?? [];
  return (
    <>
      <Legend names={names} />
      <div className="flex flex-wrap justify-center gap-6">
        {pies.map((pie) => {
          const total = pie.slices.reduce((n, s) => n + s.value, 0) || 1;
          let angle = 0;
          return (
            <div key={pie.label} className="text-center">
              <svg viewBox="0 0 220 220" className="w-52" role="img" aria-label={`${v.title}, ${pie.label}`}>
                {pie.slices.map((s, i) => {
                  if (s.value <= 0) return null;
                  const a0 = angle;
                  const a1 = angle + (s.value / total) * Math.PI * 2;
                  angle = a1;
                  const mid = (a0 + a1) / 2;
                  const showLabel = s.value / total >= 0.05;
                  const full = a1 - a0 >= Math.PI * 2 - 1e-6;
                  return (
                    <g key={s.name}>
                      {full ? (
                        <circle cx={110} cy={110} r={100} fill={PALETTE[i % PALETTE.length]} />
                      ) : (
                        <path
                          d={arc(110, 110, 100, a0, a1)}
                          fill={PALETTE[i % PALETTE.length]}
                          stroke="var(--surface)"
                          strokeWidth={1.5}
                        />
                      )}
                      {showLabel && (
                        <text
                          x={110 + 66 * Math.sin(mid)}
                          y={110 - 66 * Math.cos(mid) + 4}
                          textAnchor="middle"
                          fontSize="12"
                          fontWeight={600}
                          fill="#fff"
                        >
                          {s.value}%
                        </text>
                      )}
                      <title>{`${s.name}: ${s.value}%`}</title>
                    </g>
                  );
                })}
              </svg>
              <p className="mt-1 text-sm font-semibold">{pie.label}</p>
              <p className="text-[11px] text-muted">
                {pie.slices
                  .filter((s) => s.value / total < 0.05)
                  .map((s) => `${s.name} ${s.value}%`)
                  .join(" · ")}
              </p>
            </div>
          );
        })}
      </div>
    </>
  );
}

// ── Table ──────────────────────────────────────────────────────────────

function DataTable({ v }: { v: Visual }) {
  if (!v.table) return null;
  return (
    <div className="overflow-x-auto">
      <table className="mx-auto min-w-[20rem] border-collapse text-sm">
        <thead>
          <tr>
            {v.table.columns.map((c, i) => (
              <th
                key={c}
                className={`border border-line bg-surface-2 px-4 py-2 font-semibold ${i > 0 ? "text-right" : "text-left"}`}
              >
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {v.table.rows.map((r) => (
            <tr key={r[0]}>
              {r.map((cell, i) => (
                <td
                  key={i}
                  className={`border border-line px-4 py-2 ${i > 0 ? "text-right tabular-nums" : "font-medium"}`}
                >
                  {cell}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {v.unit && (
        <p className="mt-2 text-center text-[11px] text-muted">Figures in {v.unit}</p>
      )}
    </div>
  );
}

// ── Process ────────────────────────────────────────────────────────────

function Process({ v }: { v: Visual }) {
  const steps = v.steps ?? [];
  return (
    <ol className="grid gap-x-2 gap-y-3 sm:grid-cols-3">
      {steps.map((s, i) => (
        <li key={s.label} className="relative flex gap-3 rounded-lg border border-line bg-surface-2/60 p-3">
          <span className="grid size-6 shrink-0 place-items-center rounded-full bg-ink text-[11px] font-bold text-canvas">
            {i + 1}
          </span>
          <div className="text-[13px] leading-snug">
            <p className="font-semibold">{s.label}</p>
            {s.detail && <p className="mt-0.5 text-muted">{s.detail}</p>}
          </div>
          {i < steps.length - 1 && (
            <span aria-hidden className="absolute -bottom-3 left-1/2 text-xs text-muted sm:hidden">
              ↓
            </span>
          )}
        </li>
      ))}
    </ol>
  );
}
