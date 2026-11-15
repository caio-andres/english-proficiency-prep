package lint

import (
	"regexp"
	"strings"
)

// verbs are the base forms a learner most often leaves bare after a
// preposition. Keeping the list explicit avoids the false positives a
// part-of-speech guess would produce on words that are both noun and
// verb ("work", "study", "use").
const verbs = `lose|create|make|do|study|learn|write|read|go|get|take|give|improve|use|build|start|finish|practice|practise|speak|think|try|become|choose|send|help|put|find|know|spend|develop|apply|move|travel|save|pay|teach|understand|prepare`

// modals introduce a bare infinitive, so a noun appearing there is a
// word-class error rather than a typo.
const modals = `will|would|can|could|should|must|may|might|to|then|and|or`

var rules []Rule

// Rules returns every rule, built once on first use.
func Rules() []Rule {
	if rules != nil {
		return rules
	}
	rules = []Rule{
		// ── 1. Uncountable nouns ────────────────────────────────────────
		{
			Name:     "uncountable-plural",
			Category: CatUncountable,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)\b(homeworks|informations|advices|feedbacks|knowledges|equipments|softwares|medias|datas|newses|luggages|furnitures|moneys|aircrafts)\b`),
			Message: "This noun is uncountable in English and never takes a plural -s.",
			Suggest: func(m []string) string {
				singular := strings.TrimSuffix(strings.ToLower(m[1]), "es")
				if !uncountableBase[singular] {
					singular = strings.TrimSuffix(strings.ToLower(m[1]), "s")
				}
				if fix, ok := uncountableFix[strings.ToLower(m[1])]; ok {
					return fix
				}
				return singular
			},
		},
		{
			Name:     "uncountable-plural-quantified",
			Category: CatUncountable,
			Severity: SevWarning,
			Pattern: regexp.MustCompile(`(?i)\b(many|some|few|several|two|three|four|various|these|those|\d+)\s+(researches|progresses|trainings|evidences|staffs|behaviours|behaviors)\b`),
			Message: "Uncountable here. Quantify it with a measure phrase instead of a plural.",
			Suggest: func(m []string) string {
				return "e.g. “several pieces of " + strings.ToLower(m[2])[:len(m[2])-2] + "”"
			},
		},

		// ── 2. Gerund after a preposition ───────────────────────────────
		{
			Name:     "bare-verb-after-preposition",
			Category: CatGerund,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)\b(without|instead of|interested in|good at|capable of|responsible for|passionate about|focus on|focused on|before|after|by|think about|worry about|dream of|succeed in|look forward to|aim at|insist on|keen on)\s+(` + verbs + `)\b`),
			Message:  "A verb following a preposition takes the -ing form.",
			Suggest: func(m []string) string {
				return m[1] + " " + gerund(m[2])
			},
		},
		{
			Name:     "gerund-coordination",
			Category: CatGerund,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)\b(about|at|in|of|for|on|without)\s+(\w+ing)\s+and\s+(` + verbs + `)\b`),
			Message:  "When two verbs share one preposition, both take -ing.",
			Suggest: func(m []string) string {
				return m[1] + " " + m[2] + " and " + gerund(m[3])
			},
		},

		// ── 3. Missing subject ──────────────────────────────────────────
		{
			Name:     "missing-it-subject",
			Category: CatSubject,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)(^|[.!?]\s+|,\s+|\bbut\s+|\band\s+|\bbecause\s+|\bthat\s+)(is|was)\s+(important|necessary|possible|impossible|difficult|easy|clear|true|common|essential|likely|obvious)\b`),
			Message:  "English requires an explicit subject. Portuguese drops it; English cannot.",
			Suggest: func(m []string) string {
				return "It " + strings.ToLower(m[2]) + " " + m[3]
			},
		},
		{
			Name:     "has-for-there-are",
			Category: CatSubject,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)(^|[.!?]\s+)(has|have)\s+(many|a lot of|some|several|lots of)\b`),
			Message:  "“There is/are” expresses existence; “has” needs an owner.",
			Suggest: func(m []string) string {
				return "There are " + strings.ToLower(m[3])
			},
		},
		{
			Name:     "missing-subject-subordinate",
			Category: CatSubject,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)\b(when|if|while|after|before|because|although)\s+(start|finish|arrive|study|write|go|take|begin|decide|choose)\s+(my|the|a|an|this|that|his|her|their)\b`),
			Message:  "The subordinate clause has no subject.",
			Suggest: func(m []string) string {
				return m[1] + " I " + strings.ToLower(m[2]) + " " + m[3]
			},
		},

		// ── 4. Prepositions that do not transfer ────────────────────────
		{
			Name:     "pass-in-exam",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\bpass(ed|es|ing)?\s+in\s+(the\s+|an?\s+|my\s+)?(exam|test|IELTS|TOEFL|course|interview|subject)\b`),
			Message:  "“Pass” takes a direct object in English — no preposition (passar em → pass).",
			Suggest:  func(m []string) string { return "pass the " + strings.ToLower(m[3]) },
		},
		{
			Name:     "depends-of",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\bdepend(s|ed|ing)?\s+of\b`),
			Message:  "Fixed collocation: depend on.",
			Suggest:  func(m []string) string { return "depend" + strings.ToLower(m[1]) + " on" },
		},
		{
			Name:     "married-with",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\bmarried\s+with\b`),
			Message:  "Fixed collocation: married to.",
			Suggest:  func([]string) string { return "married to" },
		},
		{
			Name:     "leave-country",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\b(go|going|went|move|moving)\s+out\s+(to|of)\s+(Brazil|the country|my country)\b`),
			Message:  "“Sair do país” is one verb in English: leave.",
			Suggest:  func(m []string) string { return "leave " + m[3] },
		},
		{
			Name:     "live-out-country",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\b(live|living|work|working|study|studying)\s+out\s+(Brazil|the country|my country)\b`),
			Message:  "“Outside” is the preposition for being beyond a place.",
			Suggest:  func(m []string) string { return strings.ToLower(m[1]) + " outside " + m[2] },
		},
		{
			Name:     "discuss-about",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\bdiscuss(ed|es|ing)?\s+about\b`),
			Message:  "“Discuss” takes a direct object — no “about”.",
			Suggest:  func(m []string) string { return "discuss" + strings.ToLower(m[1]) },
		},
		{
			Name:     "explain-me",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\bexplain\s+(me|us|him|her|them)\b`),
			Message:  "“Explain” needs “to” before the person.",
			Suggest:  func(m []string) string { return "explain to " + strings.ToLower(m[1]) },
		},
		{
			Name:     "in-the-same-time",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\bin\s+the\s+same\s+time\b`),
			Message:  "Fixed phrase: at the same time.",
			Suggest:  func([]string) string { return "at the same time" },
		},
		{
			Name:     "have-years-old",
			Category: CatPreposition,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\b(have|has|had)\s+(\d+|twenty|thirty|forty)\s*(-|\s)?\s*years?\s+old\b`),
			Message:  "Age uses “be”, not “have” (ter 21 anos → be 21 years old).",
			Suggest:  func(m []string) string { return "be " + m[2] + " years old" },
		},

		// ── 5. Articles ─────────────────────────────────────────────────
		{
			Name:     "missing-the-country",
			Category: CatArticle,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)\b(to|in|from|of|at|for|into|within)\s+(Netherlands|United States|United Kingdom|Philippines|Czech Republic|Emirates|Maldives)\b`),
			Message: "Plural country names and those containing Kingdom/States/Republic take “the”.",
			Suggest: func(m []string) string {
				return strings.ToLower(m[1]) + " the " + m[2]
			},
		},
		{
			Name:     "missing-the-country-subject",
			Category: CatArticle,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)(^|[.!?]\s+)(Netherlands|Philippines|United States|United Kingdom)\b`),
			Message:  "This country name needs “the” even as the subject.",
			Suggest:  func(m []string) string { return "The " + m[2] },
		},

		// ── 6. Noun used where the verb belongs ─────────────────────────
		{
			Name:     "noun-for-verb",
			Category: CatWordClass,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\b(` + modals + `)\s+(choice|advice|success|belief|practice|loss|growth|decision)\b`),
			Message:  "This slot needs a verb; you used the noun.",
			Suggest: func(m []string) string {
				if v, ok := nounToVerb[strings.ToLower(m[2])]; ok {
					return strings.ToLower(m[1]) + " " + v
				}
				return ""
			},
		},
		{
			Name:     "do-the-choice",
			Category: CatWordClass,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\b(do|doing|did|does)\s+(the|a|my)\s+(choice|decision)\b`),
			Message:  "Collocation: make a choice / make a decision.",
			Suggest:  func(m []string) string { return "make a " + strings.ToLower(m[3]) },
		},

		// ── 7. Relative clauses ─────────────────────────────────────────
		{
			Name:     "relative-missing-preposition",
			Category: CatRelative,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)\bthe\s+(\w+)\s+that\s+I\s+(will\s+|am\s+going\s+to\s+)?(study|work|live|stay|arrive)(\s*[.,;!?]|\s*$)`),
			Message: "The clause is complete without an object, so it needs “where” or a trailing preposition.",
			Suggest: func(m []string) string {
				return "the " + m[1] + " where I " + strings.TrimSpace(m[2]) + " " + m[3] +
					"  (or: that I " + strings.TrimSpace(m[2]) + " " + m[3] + " at)"
			},
		},

		// ── 8. Tense ────────────────────────────────────────────────────
		{
			Name:     "am-agree",
			Category: CatTense,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\b(am|is|are|was|were)\s+agree\b`),
			Message:  "“Agree” is a full verb, not an adjective.",
			Suggest:  func([]string) string { return "I agree / I disagree" },
		},
		{
			Name:     "past-for-present-state",
			Category: CatTense,
			Severity: SevWarning,
			Pattern: regexp.MustCompile(`(?i)\b(the\s+)?(plan|timeline|idea|schedule|approach|option)\s+(worked|sounded|seemed)\s+(for\s+me|good|fine)\b`),
			Message: "This describes a state that still holds, so it takes present simple.",
			Suggest: func(m []string) string {
				return strings.TrimSpace(m[1]+m[2]) + " " + presentOf(m[3]) + " " + m[4]
			},
		},

		// ── 9. Academic register ────────────────────────────────────────
		{
			Name:     "contraction",
			Category: CatRegister,
			Severity: SevWarning,
			Pattern: regexp.MustCompile(`(?i)\b(don't|doesn't|didn't|can't|won't|isn't|aren't|wasn't|weren't|it's|that's|I'm|they're|we're|you're|hasn't|haven't|shouldn't|wouldn't)\b`),
			Message: "Contractions are informal. Academic writing spells both words out.",
		},
		{
			Name:     "vague-quantifier",
			Category: CatRegister,
			Severity: SevWarning,
			Pattern:  regexp.MustCompile(`(?i)\b(a lot of people|lots of people|many many|things|stuff|a lot of things|big problem|very big|very important|very good|very bad)\b`),
			Message:  "Too vague for band 7. Replace with a precise academic phrase.",
			Suggest: func(m []string) string {
				if fix, ok := registerFix[strings.ToLower(m[1])]; ok {
					return fix
				}
				return ""
			},
		},
		{
			Name:     "absolute-claim",
			Category: CatRegister,
			Severity: SevHint,
			Pattern: regexp.MustCompile(`(?i)\b(always|never|everyone|nobody|all people|every person|everybody)\b`),
			Message: "An absolute claim is easy to attack. Hedge it (tends to, in most cases, broadly).",
		},
		{
			Name:     "weak-opinion-phrase",
			Category: CatRegister,
			Severity: SevHint,
			Tasks:    []Task{Task2},
			Pattern:  regexp.MustCompile(`(?i)\b(I think|in my opinion|I guess|nowadays)\b`),
			Message:  "Correct, but what every candidate writes. Stronger alternatives score higher for range.",
			Suggest: func(m []string) string {
				if fix, ok := registerFix[strings.ToLower(m[1])]; ok {
					return fix
				}
				return "I would argue that / In my view"
			},
		},
		{
			Name:     "percent-vs-percentage",
			Category: CatRegister,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s*percentage\b`),
			Message:  "“Percent” follows a number; “percentage” does not.",
			Suggest:  func(m []string) string { return m[1] + " percent" },
		},

		// ── 10. Task 1 only: no causes, no opinions ─────────────────────
		{
			Name:     "task1-causal-claim",
			Category: CatStructure,
			Severity: SevError,
			Tasks:    []Task{Task1},
			Pattern: regexp.MustCompile(`(?i)\b(because|due to|owing to|as a result of|thanks to|the reason (is|was|for))\b`),
			Message: "Task 1 reports data; it never explains causes. The chart does not contain the why.",
		},
		{
			Name:     "task1-opinion",
			Category: CatStructure,
			Severity: SevError,
			Tasks:    []Task{Task1},
			Pattern: regexp.MustCompile(`(?i)\b(I think|I believe|in my opinion|I would argue|should|must be|this is (good|bad|positive|negative)|unfortunately|worryingly)\b`),
			Message: "No opinions in Task 1. Save every judgement for Task 2.",
		},
		{
			Name:     "task1-prompt-word-reuse",
			Category: CatStructure,
			Severity: SevWarning,
			Tasks:    []Task{Task1},
			Pattern:  regexp.MustCompile(`(?i)^[^.!?]*\b(shows|show)\b`),
			Message:  "“Shows” is the prompt's own word, so reusing it earns nothing for paraphrasing.",
			Suggest:  func([]string) string { return "illustrates / depicts / compares / presents" },
		},

		// ── Subject–verb agreement ──────────────────────────────────────
		{
			Name:     "plural-subject-singular-verb",
			Category: CatTense,
			Severity: SevError,
			// The intervening prepositional phrase is what trips learners
			// up: they agree the verb with the nearest noun ("trend")
			// instead of the real subject ("advantages").
			Pattern: regexp.MustCompile(`(?i)\b(advantages|disadvantages|benefits|drawbacks|people|students|children|governments|companies|factors|reasons|countries|workers|parents)\s+(?:(?:of|in|for|to|from|about|among|behind)\s+(?:the\s+|this\s+|these\s+|those\s+|a\s+|such\s+)?(?:\w+\s+){0,2})?(is|was|has)\b`),
			Message: "Plural subject takes a plural verb. Agree it with the subject, not the nearest noun.",
			Suggest: func(m []string) string {
				return strings.ToLower(m[1]) + " … " + pluralVerb(m[2])
			},
		},
		{
			Name:     "far-more-than-outweigh",
			Category: CatRegister,
			Severity: SevWarning,
			Pattern: regexp.MustCompile(`(?i)\b(advantages|benefits)\s+(is|are)\s+far more than\s+(the\s+)?(disadvantages|drawbacks)\b`),
			Message: "Clumsy comparative. The idiom examiners expect here is “outweigh”.",
			Suggest: func(m []string) string {
				return "the " + strings.ToLower(m[1]) + " far outweigh the " + strings.ToLower(m[4])
			},
		},

		// ── Memorised connectors and double concession ─────────────────
		{
			Name:     "double-connector",
			Category: CatRegister,
			Severity: SevError,
			Pattern: regexp.MustCompile(`(?i)\b(although|though|while|whereas|despite|even though)\b[^.!?;]{0,160}?\bhowever\b`),
			Message: "Two concession connectors in one sentence. English uses one or the other, never both.",
			Suggest: func(m []string) string {
				return "keep “" + strings.ToLower(m[1]) + "” and drop “however” (or the reverse)"
			},
		},
		{
			Name:     "elaborate-transitive",
			Category: CatRegister,
			Severity: SevError,
			Pattern:  regexp.MustCompile(`(?i)\bto elaborate\s+(it|this|that)\b`),
			Message:  "“Elaborate” is intransitive here — it takes no object.",
			Suggest:  func([]string) string { return "To elaborate, / To expand on this," },
		},
		{
			Name:     "make-it-clear-phrase",
			Category: CatRegister,
			Severity: SevWarning,
			Pattern:  regexp.MustCompile(`(?i)\bto make it (more\s+)?clear(er)?\b`),
			Message:  "Awkward. A single adverbial does the same job.",
			Suggest:  func([]string) string { return "To clarify, / More precisely," },
		},
		{
			Name:     "memorised-phrase",
			Category: CatRegister,
			Severity: SevWarning,
			Pattern: regexp.MustCompile(`(?i)\b(it is quite evident that|in this fast-paced world|since time immemorial|it is a mixed blessing|the aforementioned|last but not least|plastic money|in a nutshell|at the end of the day)\b`),
			Message: "Recognisable coaching-course filler. Examiners discount memorised phrases, and some mark them down.",
		},

		// ── 10. Task 2 only ────────────────────────────────────────────
		{
			Name:     "task2-rhetorical-question",
			Category: CatStructure,
			Severity: SevWarning,
			Tasks:    []Task{Task2},
			Pattern:  regexp.MustCompile(`\?`),
			Message:  "Rhetorical questions weaken an academic essay. State the claim instead.",
		},
	}
	return rules
}

var uncountableBase = map[string]bool{"research": true, "progress": true, "evidence": true}

var uncountableFix = map[string]string{
	"homeworks":    "homework (or: pieces of homework / assignments)",
	"informations": "information",
	"advices":      "advice (or: pieces of advice)",
	"feedbacks":    "feedback",
	"knowledges":   "knowledge",
	"equipments":   "equipment",
	"softwares":    "software",
	"medias":       "media",
	"datas":        "data (already plural)",
	"newses":       "news",
	"luggages":     "luggage",
	"furnitures":   "furniture",
	"moneys":       "money",
	"aircrafts":    "aircraft",
}

var nounToVerb = map[string]string{
	"choice":   "choose",
	"advice":   "advise",
	"success":  "succeed",
	"belief":   "believe",
	"practice": "practise",
	"loss":     "lose",
	"growth":   "grow",
	"decision": "decide",
}

var registerFix = map[string]string{
	"a lot of people":   "a significant proportion of the population",
	"lots of people":    "a significant proportion of the population",
	"things":            "factors / aspects / elements",
	"stuff":             "factors / aspects / elements",
	"a lot of things":   "a range of factors",
	"big problem":       "a pressing issue",
	"very big":          "substantial / considerable",
	"very important":    "crucial / vital",
	"very good":         "highly beneficial",
	"very bad":          "severely detrimental",
	"many many":         "a great many",
	"i think":           "I would argue that",
	"in my opinion":     "In my view",
	"i guess":           "It appears that",
	"nowadays":          "in recent decades / at present",
}

func gerund(v string) string {
	lv := strings.ToLower(v)
	// British spelling throughout, matching nounToVerb. IELTS accepts
	// either variety but penalises mixing them within one answer.
	switch lv {
	case "practice", "practise":
		return "practising"
	}
	switch {
	case strings.HasSuffix(lv, "ie"):
		return lv[:len(lv)-2] + "ying"
	case lv == "be":
		return "being"
	case strings.HasSuffix(lv, "e"):
		return lv[:len(lv)-1] + "ing"
	case strings.HasSuffix(lv, "c"):
		return lv + "king"
	default:
		return lv + "ing"
	}
}

func presentOf(past string) string {
	switch strings.ToLower(past) {
	case "worked":
		return "works"
	case "sounded":
		return "sounds"
	case "seemed":
		return "seems"
	}
	return past
}

// ── Over-use checks, which need counting rather than matching ──────────

var veryRe = regexp.MustCompile(`(?i)\bvery\b`)
var linkerRe = regexp.MustCompile(`(?i)\b(however|furthermore|moreover|in addition|nevertheless|conversely|by contrast|as a result|consequently|therefore|for instance|for example|admittedly|whereas|while|on balance|in conclusion|to summarise|to summarize|what is more)\b`)

func overuseFindings(text string) []Finding {
	var out []Finding
	if n := len(veryRe.FindAllString(text, -1)); n > 2 {
		out = append(out, Finding{
			Rule:       "very-overuse",
			Category:   CatRegister,
			CategoryNm: CatRegister.Name(),
			Severity:   SevWarning,
			Message:    "“Very” appears " + itoa(n) + " times. Each one is a stronger adjective you did not use.",
			Suggestion: "substantial, crucial, severe, considerable",
		})
	}
	if n := len(linkerRe.FindAllString(text, -1)); n > 10 {
		out = append(out, Finding{
			Rule:       "linker-overuse",
			Category:   CatStructure,
			CategoryNm: CatStructure.Name(),
			Severity:   SevWarning,
			Message:    "" + itoa(n) + " linking phrases. Over-use is penalised as mechanical; roughly one per paragraph is right.",
		})
	}
	return out
}

// ── Structural checklist ───────────────────────────────────────────────

var positionRe = regexp.MustCompile(`(?i)\b(I would argue|in my view|I am convinced|I firmly believe|I believe|outweigh|I disagree|I agree|this essay will)\b`)
var overviewRe = regexp.MustCompile(`(?i)\b(overall|in general|broadly|it is clear that|the most striking)\b`)
var figureRe = regexp.MustCompile(`\d`)
var concessionRe = regexp.MustCompile(`(?i)\b(while it is true|admittedly|granted|although|critics argue|it could be argued|this overlooks)\b`)
var hedgeRe = regexp.MustCompile(`(?i)\b(tends to|tend to|is likely to|are likely to|in most cases|arguably|may well|broadly speaking|generally|often)\b`)
var exampleRe = regexp.MustCompile(`(?i)\b(for instance|for example|such as|a clear illustration|take .{1,30}, for example)\b`)

func checklist(text string, task Task, rep Report) []Check {
	common := []Check{
		{
			ID:     "word-count",
			Label:  "Meets the word minimum",
			Passed: rep.WordCount >= rep.MinWords,
			Detail: itoa(rep.WordCount) + " / " + itoa(rep.MinWords) + " words",
		},
		{
			ID:     "paragraphs",
			Label:  "Four paragraphs",
			Passed: rep.Paragraphs == 4,
			Detail: itoa(rep.Paragraphs) + " found (separate them with a blank line)",
		},
		{
			ID:     "no-errors",
			Label:  "No mechanical errors",
			Passed: rep.Counts.Errors == 0,
		},
	}

	if task == Task1 {
		return append(common,
			Check{
				ID:     "overview",
				Label:  "Has an overview paragraph",
				Passed: overviewRe.MatchString(text),
				Detail: "Look for “Overall, …” — the most commonly skipped paragraph in Task 1",
			},
			Check{
				ID:     "figures",
				Label:  "Quotes specific figures",
				Passed: len(figureRe.FindAllString(text, -1)) >= 4,
				Detail: "Paragraphs 3 and 4 must carry exact numbers with units",
			},
			Check{
				ID:     "comparison",
				Label:  "Uses a comparison connector",
				Passed: regexp.MustCompile(`(?i)\b(whereas|while|by contrast|compared with|compared to|than)\b`).MatchString(text),
				Detail: "“Whereas” is the strongest Task 1 connector; use it at least once",
			},
		)
	}

	return append(common,
		Check{
			ID:     "position",
			Label:  "States a clear position",
			Passed: positionRe.MatchString(text),
			Detail: "The introduction must leave no doubt which side you are on",
		},
		Check{
			ID:     "linkers",
			Label:  "Uses linking phrases",
			Passed: len(linkerRe.FindAllString(text, -1)) >= 3,
			Detail: "Roughly one per paragraph",
		},
		Check{
			ID:     "example",
			Label:  "Supports claims with examples",
			Passed: exampleRe.MatchString(text),
			Detail: "Specific and named beats vague and safe — examiners do not fact-check",
		},
		Check{
			ID:     "concession",
			Label:  "Concedes the opposing view",
			Passed: concessionRe.MatchString(text),
			Detail: "The band 7 move: acknowledge the other side, then defeat it",
		},
		Check{
			ID:     "hedging",
			Label:  "Hedges its claims",
			Passed: hedgeRe.MatchString(text),
			Detail: "tends to / is likely to / in most cases",
		},
	)
}

func pluralVerb(singular string) string {
	switch strings.ToLower(singular) {
	case "is":
		return "are"
	case "was":
		return "were"
	case "has":
		return "have"
	}
	return singular
}
