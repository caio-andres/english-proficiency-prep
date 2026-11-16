"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ModuleId } from "@/lib/types";
import { ExamCountdown } from "./ExamCountdown";
import { cx, MODULE_META, ModuleIcon } from "./ui";

const MODULES: ModuleId[] = ["listening", "reading", "writing", "speaking"];

export function SiteHeader() {
  const path = usePathname();
  const active = (href: string) =>
    href === "/" ? path === "/" : path.startsWith(href);

  return (
    <header className="sticky top-0 z-30 border-b border-line bg-canvas/85 backdrop-blur-md">
      <div className="mx-auto flex h-14 max-w-7xl items-center gap-3 px-4 sm:px-6">
        <Link href="/" className="flex items-center gap-2.5">
          <span className="grid size-7 place-items-center rounded-lg bg-ink text-[11px] font-bold tracking-tight text-canvas">
            EP
          </span>
          <span className="hidden text-sm font-semibold tracking-tight sm:inline">
            Proficiency Prep
          </span>
        </Link>

        <span
          className="hidden rounded-full border border-line px-2.5 py-0.5 text-xs font-medium text-muted md:inline"
          title="More exams (General Training, TOEFL) are planned"
        >
          IELTS Academic
        </span>

        <nav className="ml-2 flex min-w-0 flex-1 items-center gap-0.5 overflow-x-auto">
          {MODULES.map((m) => {
            const meta = MODULE_META[m];
            const on = active(meta.href);
            return (
              <Link
                key={m}
                href={meta.href}
                className={cx(
                  "flex items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm transition-colors",
                  on
                    ? "bg-surface font-medium text-ink shadow-sm ring-1 ring-line"
                    : "text-muted hover:text-ink",
                )}
              >
                <ModuleIcon
                  module={m}
                  className={cx("size-4", on ? meta.text : "")}
                />
                <span className="hidden sm:inline">{meta.label}</span>
              </Link>
            );
          })}
          <span className="mx-1 h-5 w-px bg-line" />
          {[
            { href: "/history", label: "Progress" },
            { href: "/rules", label: "Rules" },
          ].map((l) => (
            <Link
              key={l.href}
              href={l.href}
              className={cx(
                "rounded-lg px-2.5 py-1.5 text-sm transition-colors",
                active(l.href)
                  ? "bg-surface font-medium text-ink shadow-sm ring-1 ring-line"
                  : "text-muted hover:text-ink",
              )}
            >
              {l.label}
            </Link>
          ))}
        </nav>

        <ExamCountdown />
      </div>
    </header>
  );
}
