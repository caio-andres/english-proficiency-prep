import Link from "next/link";
import type { ComponentProps, ReactNode } from "react";
import type { ModuleId } from "@/lib/types";

/** Joins class names, skipping falsy ones. */
export function cx(...parts: (string | false | null | undefined)[]) {
  return parts.filter(Boolean).join(" ");
}

// ── Surfaces ───────────────────────────────────────────────────────────

export function Card({
  className,
  ...props
}: ComponentProps<"div">) {
  return (
    <div
      className={cx(
        "rounded-2xl border border-line bg-surface",
        className,
      )}
      {...props}
    />
  );
}

export function SectionLabel({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) {
  return (
    <h2
      className={cx(
        "text-[11px] font-semibold uppercase tracking-[0.08em] text-muted",
        className,
      )}
    >
      {children}
    </h2>
  );
}

export function PageHeader({
  eyebrow,
  title,
  children,
  actions,
}: {
  eyebrow?: ReactNode;
  title: ReactNode;
  children?: ReactNode;
  actions?: ReactNode;
}) {
  return (
    <header className="mb-8 flex flex-wrap items-end justify-between gap-4">
      <div className="max-w-2xl">
        {eyebrow && (
          <p className="mb-1.5 text-xs font-medium text-muted">{eyebrow}</p>
        )}
        <h1 className="text-2xl font-semibold tracking-tight sm:text-[28px]">
          {title}
        </h1>
        {children && (
          <div className="mt-2 text-[15px] leading-relaxed text-muted">
            {children}
          </div>
        )}
      </div>
      {actions && <div className="flex gap-2">{actions}</div>}
    </header>
  );
}

// ── Controls ───────────────────────────────────────────────────────────

type Variant = "primary" | "secondary" | "ghost";
type Size = "sm" | "md";

const VARIANT: Record<Variant, string> = {
  primary:
    "bg-accent text-accent-ink hover:opacity-90 disabled:opacity-40 shadow-sm",
  secondary:
    "border border-line bg-surface text-ink hover:bg-surface-2 disabled:opacity-40",
  ghost: "text-muted hover:bg-surface-2 hover:text-ink disabled:opacity-40",
};

const SIZE: Record<Size, string> = {
  sm: "h-8 px-3 text-[13px] gap-1.5",
  md: "h-10 px-4 text-sm gap-2",
};

export function Button({
  variant = "secondary",
  size = "md",
  className,
  ...props
}: ComponentProps<"button"> & { variant?: Variant; size?: Size }) {
  return (
    <button
      className={cx(
        "inline-flex shrink-0 items-center justify-center rounded-lg font-medium transition-colors disabled:cursor-not-allowed",
        VARIANT[variant],
        SIZE[size],
        className,
      )}
      {...props}
    />
  );
}

export function ButtonLink({
  variant = "secondary",
  size = "md",
  className,
  ...props
}: ComponentProps<typeof Link> & { variant?: Variant; size?: Size }) {
  return (
    <Link
      className={cx(
        "inline-flex shrink-0 items-center justify-center rounded-lg font-medium transition-colors",
        VARIANT[variant],
        SIZE[size],
        className,
      )}
      {...props}
    />
  );
}

/** A row of mutually exclusive options, e.g. Task 1 / Task 2. */
export function Segmented<T extends string>({
  value,
  options,
  onChange,
  size = "md",
}: {
  value: T;
  options: { value: T; label: ReactNode }[];
  onChange: (v: T) => void;
  size?: Size;
}) {
  return (
    <div className="inline-flex rounded-lg border border-line bg-surface-2 p-0.5">
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          onClick={() => onChange(o.value)}
          aria-pressed={value === o.value}
          className={cx(
            "rounded-md font-medium transition-colors",
            size === "sm" ? "px-2.5 py-1 text-xs" : "px-3.5 py-1.5 text-sm",
            value === o.value
              ? "bg-surface text-ink shadow-sm"
              : "text-muted hover:text-ink",
          )}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}

// ── Feedback ───────────────────────────────────────────────────────────

export function Alert({
  tone = "error",
  children,
}: {
  tone?: "error" | "success" | "info";
  children: ReactNode;
}) {
  const style = {
    error:
      "border-red-200 bg-red-50 text-red-900 dark:border-red-900/60 dark:bg-red-950/30 dark:text-red-200",
    success:
      "border-emerald-200 bg-emerald-50 text-emerald-900 dark:border-emerald-900/60 dark:bg-emerald-950/30 dark:text-emerald-200",
    info: "border-line bg-surface-2 text-ink",
  }[tone];
  return (
    <div className={cx("rounded-xl border px-4 py-3 text-sm", style)}>
      {children}
    </div>
  );
}

export function Loading({ label = "Loading…" }: { label?: string }) {
  return (
    <div className="flex items-center gap-3 py-16 text-sm text-muted">
      <span className="size-4 animate-spin rounded-full border-2 border-line border-t-accent" />
      {label}
    </div>
  );
}

// ── Bands ──────────────────────────────────────────────────────────────

export function formatBand(b?: number | null) {
  if (b === undefined || b === null) return "—";
  return Number.isInteger(b) ? b.toFixed(1) : String(b);
}

export function BandBadge({
  band,
  size = "md",
}: {
  band?: number | null;
  size?: "md" | "lg";
}) {
  return (
    <span
      className={cx(
        "inline-flex items-baseline gap-1 font-semibold tabular-nums",
        size === "lg" ? "text-4xl" : "text-lg",
      )}
    >
      {formatBand(band)}
    </span>
  );
}

// ── Modules ────────────────────────────────────────────────────────────

export const MODULE_META: Record<
  ModuleId,
  { label: string; href: string; text: string; bg: string; soft: string }
> = {
  listening: {
    label: "Listening",
    href: "/listening",
    text: "text-listening",
    bg: "bg-listening",
    soft: "bg-listening/10",
  },
  reading: {
    label: "Reading",
    href: "/reading",
    text: "text-reading",
    bg: "bg-reading",
    soft: "bg-reading/10",
  },
  writing: {
    label: "Writing",
    href: "/writing",
    text: "text-writing",
    bg: "bg-writing",
    soft: "bg-writing/10",
  },
  speaking: {
    label: "Speaking",
    href: "/speaking",
    text: "text-speaking",
    bg: "bg-speaking",
    soft: "bg-speaking/10",
  },
};

export function ModuleIcon({
  module,
  className = "size-5",
}: {
  module: ModuleId;
  className?: string;
}) {
  const common = {
    className,
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.8,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
    viewBox: "0 0 24 24",
    "aria-hidden": true,
  };
  switch (module) {
    case "listening":
      return (
        <svg {...common}>
          <path d="M3 14v-2a9 9 0 0 1 18 0v2" />
          <rect x="3" y="14" width="4" height="7" rx="1.5" />
          <rect x="17" y="14" width="4" height="7" rx="1.5" />
        </svg>
      );
    case "reading":
      return (
        <svg {...common}>
          <path d="M12 6.5C10 5 7 4.5 3 5v13c4-.5 7 0 9 1.5" />
          <path d="M12 6.5C14 5 17 4.5 21 5v13c-4-.5-7 0-9 1.5" />
          <path d="M12 6.5v13" />
        </svg>
      );
    case "writing":
      return (
        <svg {...common}>
          <path d="M4 20h4L19.5 8.5a2.1 2.1 0 0 0-3-3L5 17v3Z" />
          <path d="M14.5 7.5l2 2" />
        </svg>
      );
    case "speaking":
      return (
        <svg {...common}>
          <rect x="9" y="3" width="6" height="11" rx="3" />
          <path d="M5 11a7 7 0 0 0 14 0" />
          <path d="M12 18v3" />
        </svg>
      );
  }
}
