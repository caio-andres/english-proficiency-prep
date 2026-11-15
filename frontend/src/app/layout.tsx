import type { Metadata } from "next";
import Link from "next/link";
import { ExamCountdown } from "@/components/ExamCountdown";
import "./globals.css";

export const metadata: Metadata = {
  title: "IELTS Trainer",
  description:
    "Timed IELTS Academic writing practice with a rule-based linter for Portuguese-transfer errors.",
};


export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body className="min-h-screen bg-neutral-50 text-neutral-900 antialiased dark:bg-neutral-950 dark:text-neutral-100">
        <header className="border-b border-black/10 bg-white/80 backdrop-blur dark:border-white/10 dark:bg-neutral-900/80">
          <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3">
            <Link href="/" className="font-semibold tracking-tight">
              IELTS Trainer
            </Link>
            <nav className="flex gap-4 text-sm text-neutral-600 dark:text-neutral-400">
              <Link href="/" className="hover:text-neutral-900 dark:hover:text-neutral-100">
                Write
              </Link>
              <Link href="/history" className="hover:text-neutral-900 dark:hover:text-neutral-100">
                History
              </Link>
              <Link href="/rules" className="hover:text-neutral-900 dark:hover:text-neutral-100">
                Rules
              </Link>
            </nav>
            <ExamCountdown />
          </div>
        </header>

        <main className="mx-auto max-w-6xl px-4 py-6">{children}</main>
      </body>
    </html>
  );
}
