"use client";

import { useState } from "react";
import { TestPage } from "@/components/test/TestPage";
import { TestRunner } from "@/components/test/TestRunner";
import type { Section, Test } from "@/lib/types";

export default function ReadingPage() {
  return (
    <TestPage
      module="reading"
      intro={
        <>
          Three passages, 40 questions, 60 minutes — no extra time to transfer
          answers. The clock runs down and submits for you at zero, as the
          computer-delivered test does.
        </>
      }
      tips={[
        "Spend about 20 minutes per passage; Passage 3 is the hardest, so don't overspend on 1.",
        "TRUE/FALSE/NOT GIVEN is about facts; YES/NO/NOT GIVEN is about the writer's views.",
        "Answers to most question types appear in passage order — headings and matching are the exceptions.",
        "Completion answers must use words from the passage and respect the word limit.",
      ]}
    >
      {(test, exit) => <ReadingRunner test={test} onExit={exit} />}
    </TestPage>
  );
}

function ReadingRunner({ test, onExit }: { test: Test; onExit: () => void }) {
  const [section, setSection] = useState(0);
  return (
    <TestRunner
      test={test}
      section={section}
      onSection={setSection}
      layout="split"
      limitSeconds={test.minutes * 60}
      renderSource={(s) => <Passage section={s} />}
      onExit={onExit}
    />
  );
}

function Passage({ section }: { section: Section }) {
  return (
    <article>
      <p className="text-[11px] font-semibold uppercase tracking-[0.08em] text-reading">
        Reading {section.title}
      </p>
      {section.context && (
        <p className="mt-2 text-xs text-muted">{section.context}</p>
      )}
      {section.heading && (
        <h2 className="mt-4 font-serif text-2xl font-semibold tracking-tight">
          {section.heading}
        </h2>
      )}
      <div className="mt-5 space-y-4 font-serif text-[16.5px] leading-[1.75]">
        {section.paragraphs?.map((p, i) => (
          <p key={i} className="flex gap-3">
            {p.label && (
              <span className="mt-0.5 font-sans text-sm font-bold text-reading">
                {p.label}
              </span>
            )}
            <span>{p.text}</span>
          </p>
        ))}
      </div>
    </article>
  );
}
