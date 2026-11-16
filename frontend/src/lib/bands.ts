// Marking criteria for the two productive papers, condensed from the
// public IELTS band descriptors to the lines that separate one band from
// the next. Bands 5–8 cover the range a candidate actually moves through.

export interface Criterion {
  id: string;
  label: string;
  short: string;
  bands: Record<5 | 6 | 7 | 8, string>;
}

/** Mean rounded the IELTS way: .25 and .75 round up to the half/whole. */
export function roundBand(mean: number) {
  const whole = Math.floor(mean);
  const f = mean - whole;
  if (f < 0.25) return whole;
  if (f < 0.75) return whole + 0.5;
  return whole + 1;
}

const coherence: Criterion = {
  id: "cc",
  label: "Coherence & Cohesion",
  short: "CC",
  bands: {
    5: "Some organisation, but no clear overall progression; linking words are overused, missing or wrong; paragraphing may be inadequate.",
    6: "Clear overall progression; linking is effective but sometimes faulty or mechanical; paragraphs not always logical.",
    7: "Logically organised with clear progression; a range of cohesive devices used appropriately, with some over- or under-use.",
    8: "Information sequenced logically; every aspect of cohesion handled well; paragraphing sufficient and appropriate.",
  },
};

const writingLexical: Criterion = {
  id: "lr",
  label: "Lexical Resource",
  short: "LR",
  bands: {
    5: "Limited range, minimally adequate; noticeable spelling and word-formation errors that may strain the reader.",
    6: "Adequate range; attempts less common words with some inaccuracy; errors do not impede communication.",
    7: "Enough range for flexibility and precision; less common items used with awareness of style and collocation.",
    8: "Wide range used fluently; skilful use of uncommon items; only rare errors in word choice or collocation.",
  },
};

const writingGrammar: Criterion = {
  id: "gra",
  label: "Grammatical Range & Accuracy",
  short: "GRA",
  bands: {
    5: "Limited range; complex sentences are attempted but less accurate than simple ones; frequent errors.",
    6: "A mix of simple and complex forms; some errors in grammar and punctuation that rarely reduce clarity.",
    7: "A variety of complex structures; frequent error-free sentences; good control with a few errors.",
    8: "Wide range of structures; most sentences error-free; only very occasional slips.",
  },
};

export const WRITING_CRITERIA: Record<"task1" | "task2", Criterion[]> = {
  task1: [
    {
      id: "ta",
      label: "Task Achievement",
      short: "TA",
      bands: {
        5: "Recounts detail mechanically with no clear overview; key features inadequately covered.",
        6: "Reports the information with an attempted overview; key features covered, some details irrelevant or inaccurate.",
        7: "A clear overview of the main trends or differences; key features clearly presented and highlighted.",
        8: "All requirements covered; key features clearly presented, highlighted and illustrated with data.",
      },
    },
    coherence,
    writingLexical,
    writingGrammar,
  ],
  task2: [
    {
      id: "tr",
      label: "Task Response",
      short: "TR",
      bands: {
        5: "Addresses the task only partially; a position is expressed but ideas are limited and underdeveloped.",
        6: "Addresses all parts, some more fully than others; a relevant position, though conclusions may be unclear.",
        7: "Addresses all parts; a clear position throughout; main ideas extended and supported, if sometimes over-generalised.",
        8: "Sufficiently addresses all parts; a well-developed response with relevant, extended and supported ideas.",
      },
    },
    coherence,
    writingLexical,
    writingGrammar,
  ],
};

export const SPEAKING_CRITERIA: Criterion[] = [
  {
    id: "fluency",
    label: "Fluency & Coherence",
    short: "FC",
    bands: {
      5: "Keeps going, but relies on repetition, self-correction or slow speech; overuses a few connectives.",
      6: "Willing to speak at length, though coherence slips at times; a range of connectives, not always apt.",
      7: "Speaks at length without noticeable effort; hesitation is about language, not ideas; flexible discourse markers.",
      8: "Fluent with only occasional repetition or self-correction; develops topics coherently and appropriately.",
    },
  },
  {
    id: "lexical",
    label: "Lexical Resource",
    short: "LR",
    bands: {
      5: "Manages familiar and unfamiliar topics with limited flexibility; paraphrase attempts have mixed success.",
      6: "Vocabulary wide enough to discuss topics at length; generally paraphrases successfully.",
      7: "Uses vocabulary flexibly, including some less common and idiomatic items, with some errors of choice.",
      8: "A wide resource used readily; less common and idiomatic vocabulary used skilfully.",
    },
  },
  {
    id: "grammar",
    label: "Grammatical Range & Accuracy",
    short: "GRA",
    bands: {
      5: "Basic sentence forms reasonably accurate; complex structures limited and usually contain errors.",
      6: "A mix of simple and complex forms; frequent mistakes with complex structures that rarely block meaning.",
      7: "A range of complex structures with some flexibility; frequently error-free sentences.",
      8: "A wide range used flexibly; the majority of sentences error-free.",
    },
  },
  {
    id: "pronunciation",
    label: "Pronunciation",
    short: "P",
    bands: {
      5: "Some features of band 6 but not all; mispronunciation is frequent and causes some difficulty.",
      6: "A range of features with mixed control; generally understood though some words are unclear.",
      7: "All the positive features of band 6 and some of band 8.",
      8: "A wide range of features used flexibly; easy to understand throughout; accent has minimal effect.",
    },
  },
];
