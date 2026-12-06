package grading

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/lint"
)

// Heuristic marks from measurable features. Each criterion maps one or
// two features onto the band scale; the mappings are calibrated so a
// typical intermediate essay lands at 5–6 and nothing scores above 8,
// because no count of features can show band-9 control.
type Heuristic struct{}

func (Heuristic) Info() Info { return Info{Engine: "heuristic"} }

const heuristicNote = "Offline estimate from measurable features (length, structure, linking, vocabulary range, error density). It cannot judge your ideas — read it as ±1 band."

// ── Features ───────────────────────────────────────────────────────────

var (
	tokenRe    = regexp.MustCompile(`[A-Za-z]+(?:['’-][A-Za-z]+)*`)
	sentenceRe = regexp.MustCompile(`[^.!?]+[.!?]*`)
	digitRe    = regexp.MustCompile(`\d`)
)

// linkers are the cohesive devices examiners look for in CC.
var linkers = []string{
	"however", "moreover", "furthermore", "in addition", "additionally",
	"therefore", "thus", "consequently", "as a result", "on the other hand",
	"in contrast", "by contrast", "whereas", "although", "even though",
	"nevertheless", "nonetheless", "for example", "for instance", "such as",
	"in conclusion", "to conclude", "to sum up", "overall", "firstly",
	"secondly", "finally", "similarly", "likewise", "in particular",
	"meanwhile", "subsequently", "despite", "in spite of", "hence",
	"accordingly", "instead", "namely", "notably", "conversely", "while",
	"this means", "as well as", "not only", "in other words", "admittedly",
}

// subordinators mark a sentence as complex for GRA.
var subordinators = []string{
	"although", "though", "because", "since", "while", "whereas", "which",
	"who", "whom", "whose", "that", "if", "unless", "when", "whenever",
	"where", "after", "before", "until", "once", "so that", "even if",
	"provided", "as long as",
}

// academicStems is a short Academic Word List plus the Task 1 language
// of change; a hit is any word starting with the stem.
var academicStems = []string{
	"analys", "analyz", "approach", "assess", "assum", "benefi", "concept",
	"consequen", "consist", "constitut", "context", "contribut", "crucial",
	"data", "decline", "demonstrat", "derive", "distribut", "domin", "econom",
	"emphas", "enhanc", "environment", "establish", "estimat", "evident",
	"facilitat", "factor", "fluctuat", "fundamental", "generat", "identif",
	"impact", "implement", "impli", "indicat", "individual", "infrastructur",
	"interpret", "involv", "justif", "legislat", "maintain", "marginal",
	"method", "minimis", "minimiz", "notabl", "obtain", "occupation",
	"percent", "plummet", "plateau", "policy", "potential", "predominant",
	"principl", "prior", "prioriti", "proportion", "proced", "process",
	"promot", "regulat", "relevan", "reliabl", "requir", "research",
	"resourc", "respective", "signific", "similar", "sophisticat", "specific",
	"stabl", "strateg", "substanti", "sufficien", "surge", "sustain",
	"tendenc", "theor", "transform", "trend", "ultimate", "undermin",
	"variab", "vari", "welfare", "whereas", "widespread", "consider",
	"approximate", "gradual", "dramatic", "steadi", "steep", "inevitabl",
	"advocat", "detriment", "advantag", "drawback", "alleviat", "exacerbat",
}

var fillers = []string{"um", "uh", "er", "erm", "hmm", "you know", "i mean", "sort of", "kind of", "basically"}

type features struct {
	tokens     []string
	words      int
	sentences  int
	complex    int     // sentences with a subordinator
	avgSent    float64 // words per sentence
	mattr      float64 // moving-average type/token ratio, window 50
	academic   int
	longShare  float64 // share of words of 8+ letters
	linkerUses map[string]int
}

func extract(text string) features {
	f := features{linkerUses: map[string]int{}}
	low := strings.ToLower(text)
	for _, t := range tokenRe.FindAllString(low, -1) {
		f.tokens = append(f.tokens, strings.ReplaceAll(t, "’", "'"))
	}
	f.words = len(f.tokens)
	if f.words == 0 {
		return f
	}

	long := 0
	for _, t := range f.tokens {
		if len(t) >= 8 {
			long++
		}
		for _, s := range academicStems {
			if strings.HasPrefix(t, s) {
				f.academic++
				break
			}
		}
	}
	f.longShare = float64(long) / float64(f.words)
	f.mattr = mattr(f.tokens, 50)

	for _, s := range sentenceRe.FindAllString(low, -1) {
		if len(tokenRe.FindAllString(s, -1)) < 3 {
			continue
		}
		f.sentences++
		padded := " " + strings.Join(tokenRe.FindAllString(s, -1), " ") + " "
		for _, sub := range subordinators {
			if strings.Contains(padded, " "+sub+" ") {
				f.complex++
				break
			}
		}
	}
	if f.sentences > 0 {
		f.avgSent = float64(f.words) / float64(f.sentences)
	}

	padded := " " + strings.Join(f.tokens, " ") + " "
	for _, l := range linkers {
		if n := strings.Count(padded, " "+l+" "); n > 0 {
			f.linkerUses[l] = n
		}
	}
	return f
}

// mattr is the mean type/token ratio over a sliding window. Unlike the
// plain ratio it does not fall as a text gets longer, so a 150-word
// report and a 300-word essay are on the same scale.
func mattr(tokens []string, window int) float64 {
	if len(tokens) == 0 {
		return 0
	}
	if len(tokens) <= window {
		return ttr(tokens)
	}
	var sum float64
	n := 0
	for i := 0; i+window <= len(tokens); i++ {
		sum += ttr(tokens[i : i+window])
		n++
	}
	return sum / float64(n)
}

func ttr(tokens []string) float64 {
	seen := map[string]bool{}
	for _, t := range tokens {
		seen[t] = true
	}
	return float64(len(seen)) / float64(len(tokens))
}

// errorDensity weighs grammar findings per 100 words: an error counts
// one, a warning a half.
func errorDensity(findings []lint.Finding, words int, cats func(lint.Category) bool) (float64, map[string]int) {
	var weight float64
	families := map[string]int{}
	for _, f := range findings {
		if !cats(f.Category) {
			continue
		}
		switch f.Severity {
		case lint.SevError:
			weight++
		case lint.SevWarning:
			weight += 0.5
		default:
			continue
		}
		families[f.CategoryNm]++
	}
	if words == 0 {
		return 0, families
	}
	return weight * 100 / float64(words), families
}

func grammarFamily(c lint.Category) bool { return c >= lint.CatUncountable && c <= lint.CatTense }
func lexicalFamily(c lint.Category) bool {
	return c == lint.CatUncountable || c == lint.CatWordClass || c == lint.CatRegister
}

// ── Shared criteria ────────────────────────────────────────────────────

// lexicalBand: MATTR (window 50) 0.72 ≈ 5, 0.77 ≈ 6, 0.82 ≈ 7,
// 0.87 ≈ 8, adjusted for academic vocabulary and word-choice errors.
// offset shifts the scale for speech, which is naturally more repetitive
// than writing.
func lexicalBand(f features, findings []lint.Finding, offset float64) (float64, string, []string) {
	band := 5 + (f.mattr-0.72+offset)/0.05
	per100 := float64(f.academic) * 100 / math.Max(float64(f.words), 1)
	var tips []string
	switch {
	case per100 >= 4:
		band += 0.5
	case per100 < 1:
		band--
		tips = append(tips, "Use more precise, less common vocabulary (e.g. significant, proportion, contribute, sustainable) in place of general words.")
	case per100 < 2:
		band -= 0.5
	}
	switch {
	case f.longShare > 0.16:
		band += 0.25
	case f.longShare < 0.08:
		band -= 0.5
	}
	lexD, _ := errorDensity(findings, f.words, lexicalFamily)
	switch {
	case lexD > 2:
		band -= 1
		tips = append(tips, "Word-choice and word-form errors are frequent — check noun/verb forms and uncountable nouns.")
	case lexD > 1:
		band -= 0.5
	}
	b := clampBand(band, 3, 8)
	comment := fmt.Sprintf("Vocabulary variety %.2f (moving type/token ratio), %d less common or academic words.", f.mattr, f.academic)
	return b, comment, tips
}

// grammarBand: 8 minus 1.5 bands per weighted error per 100 words — the
// linter finds only the transfer errors it has rules for, so each hit
// stands for several — then capped by how much complex structure is
// attempted: accuracy in simple sentences alone cannot reach 6.
func grammarBand(f features, findings []lint.Finding) (float64, string, []string, map[string]int) {
	d, families := errorDensity(findings, f.words, grammarFamily)
	band := 8 - d*1.5
	complexShare := 0.0
	if f.sentences > 0 {
		complexShare = float64(f.complex) / float64(f.sentences)
	}
	var tips []string
	switch {
	case complexShare < 0.15:
		band = math.Min(band, 5)
	case complexShare < 0.3:
		band = math.Min(band, 6)
	case complexShare < 0.45:
		band = math.Min(band, 7)
	}
	if complexShare < 0.3 {
		tips = append(tips, "Most sentences are simple. Add relative clauses (which/who), concessions (although/while) and conditionals.")
	}
	if f.avgSent > 0 && f.avgSent < 10 {
		band -= 0.5
	}
	if top := topFamily(families); top != "" && d > 0.5 {
		tips = append(tips, fmt.Sprintf("Your most frequent error family is %s — drill that rule before anything else.", top))
	}
	b := clampBand(band, 3, 8)
	comment := fmt.Sprintf("%.1f flagged errors per 100 words; %.0f%% of sentences are complex.", d, complexShare*100)
	return b, comment, tips, families
}

func topFamily(fam map[string]int) string {
	best, n := "", 0
	keys := make([]string, 0, len(fam))
	for k := range fam {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if fam[k] > n {
			best, n = k, fam[k]
		}
	}
	return best
}

// ── Writing ────────────────────────────────────────────────────────────

func (h Heuristic) Writing(_ context.Context, in WritingInput) (*Assessment, error) {
	if strings.TrimSpace(in.Answer) == "" {
		return nil, ErrNothingToMark
	}
	f := extract(in.Answer)
	rep := in.Report
	var improve []string

	// Task Achievement / Response: the checklist's content moves, minus
	// the official penalty for length. Length, paragraphs, linking and
	// errors are on the list too, but they belong to other criteria.
	passed, checked := 0, 0
	var missed []string
	for _, c := range rep.Checklist {
		if !taskMoves[c.ID] {
			continue
		}
		checked++
		if c.Passed {
			passed++
		} else if tip, ok := moveAdvice[c.ID]; ok {
			missed = append(missed, tip)
		} else {
			missed = append(missed, "Missing: "+c.Label+".")
		}
	}
	ratio := 0.6
	if checked > 0 {
		ratio = float64(passed) / float64(checked)
	}
	task := 4.5 + 3.5*ratio
	switch {
	case rep.WordCount < rep.MinWords/2:
		task = math.Min(task, 3)
	case rep.WordCount < rep.MinWords*3/4:
		task -= 2
	case rep.WordCount < rep.MinWords:
		task -= 1
	}
	if rep.WordCount < rep.MinWords {
		improve = append(improve, fmt.Sprintf("Write at least %d words — you wrote %d, and under-length is penalised in %s.", rep.MinWords, rep.WordCount, taskName(in.Task)))
	}
	if in.Task == lint.Task2 && rep.Paragraphs < 3 {
		task--
	}
	if in.Task == lint.Task1 && len(digitRe.FindAllString(in.Answer, -1)) < 3 {
		task--
		improve = append(improve, "Support the key features with figures from the chart.")
	}
	improve = append(improve, missed...)
	taskB := clampBand(task, 1, 8)

	// Coherence & Cohesion: variety of linking, paragraphing, overuse.
	distinct := len(f.linkerUses)
	cc := 4 + math.Min(float64(distinct), 8)*0.4
	lo, hi := 4, 5
	if in.Task == lint.Task1 {
		lo = 3
	}
	switch {
	case rep.Paragraphs <= 1:
		cc -= 1.5
		improve = append(improve, "Split the answer into paragraphs, separated by a blank line.")
	case rep.Paragraphs >= lo && rep.Paragraphs <= hi+1:
		cc += 0.5
	}
	var overused []string
	for l, n := range f.linkerUses {
		if n > 3 {
			overused = append(overused, l)
		}
	}
	sort.Strings(overused)
	if len(overused) > 0 {
		cc -= 0.5
		improve = append(improve, "Vary your linking: "+strings.Join(overused, ", ")+" is used more than three times.")
	}
	if distinct < 4 {
		improve = append(improve, "Use a wider range of cohesive devices (however, whereas, as a result, in contrast, for instance).")
	}
	ccB := clampBand(cc, 3, 8)

	lrB, lrC, lrTips := lexicalBand(f, rep.Findings, 0)
	graB, graC, graTips, _ := grammarBand(f, rep.Findings)
	improve = append(improve, lrTips...)
	improve = append(improve, graTips...)

	crit := writingCriteria[in.Task]
	if crit == nil {
		return nil, fmt.Errorf("unknown task %q", in.Task)
	}
	out := make([]Criterion, 4)
	copy(out, crit)
	out[0].Band, out[0].Comment = taskB, fmt.Sprintf("%d of %d required moves present; %d words (minimum %d).", passed, checked, rep.WordCount, rep.MinWords)
	out[1].Band, out[1].Comment = ccB, fmt.Sprintf("%d different linking devices across %d paragraphs.", distinct, rep.Paragraphs)
	out[2].Band, out[2].Comment = lrB, lrC
	out[3].Band, out[3].Comment = graB, graC

	a := finish(&Assessment{
		Engine:       "heuristic",
		Criteria:     out,
		Improvements: dedupe(improve, 6),
		Corrections:  lintCorrections(rep.Findings, 6),
		Notes:        []string{heuristicNote},
	})
	a.Summary, a.Strengths = summarise(a.Criteria)
	return a, nil
}

// taskMoves are the checklist items that test what the task asks for.
var taskMoves = map[string]bool{
	"overview": true, "figures": true, "comparison": true,
	"position": true, "example": true, "concession": true, "hedging": true,
}

var moveAdvice = map[string]string{
	"overview":   "Add an overview: one or two sentences on the main trends or differences, with no figures.",
	"figures":    "Quote specific figures from the visual to support each key feature.",
	"comparison": "Compare the data directly (whereas, while, compared with, in contrast).",
	"position":   "State your position in the introduction and hold it to the conclusion.",
	"example":    "Support each main idea with a specific example.",
	"concession": "Acknowledge the opposing view before answering it (Although some argue…).",
	"hedging":    "Hedge sweeping claims (tends to, is likely to, in many cases).",
}

func taskName(t lint.Task) string {
	if t == lint.Task1 {
		return "Task Achievement"
	}
	return "Task Response"
}

// ── Speaking ───────────────────────────────────────────────────────────

func (h Heuristic) Speaking(_ context.Context, in SpeakingInput) (*Assessment, error) {
	var texts []string
	seconds, part2 := 0, 0
	var shortAnswers, answered int
	for _, a := range in.Answers {
		t := strings.TrimSpace(a.Transcript)
		if t == "" {
			continue
		}
		texts = append(texts, t)
		seconds += a.Seconds
		if a.Part == 2 {
			part2 += a.Seconds
		} else {
			answered++
			if len(tokenRe.FindAllString(t, -1)) < 15 {
				shortAnswers++
			}
		}
	}
	all := strings.Join(texts, ". ")
	if strings.TrimSpace(all) == "" {
		return nil, ErrNothingToMark
	}
	f := extract(all)
	speech := lint.AnalyseSpeech(all)
	var improve []string

	// Fluency & Coherence: speech rate, fillers, answer length, the long turn.
	wpm := 0.0
	if seconds > 0 {
		wpm = float64(f.words) / (float64(seconds) / 60)
	}
	fc := 4 + (wpm-60)/20
	if seconds == 0 {
		fc = 5
	}
	padded := " " + strings.Join(f.tokens, " ") + " "
	nFill := 0
	for _, w := range fillers {
		nFill += strings.Count(padded, " "+w+" ")
	}
	fillRate := float64(nFill) * 100 / math.Max(float64(f.words), 1)
	switch {
	case fillRate > 6:
		fc--
		improve = append(improve, "Cut the fillers (um, you know, I mean) — pause silently instead.")
	case fillRate > 3:
		fc -= 0.5
	}
	if answered > 0 {
		switch share := float64(shortAnswers) / float64(answered); {
		case share > 0.5:
			fc--
			improve = append(improve, "Extend your Part 1 and 3 answers: answer, give a reason, add an example.")
		case share > 0.25:
			fc -= 0.5
		}
	}
	switch {
	case part2 > 0 && part2 < 60:
		fc--
		improve = append(improve, "Keep the Part 2 long turn going for close to two minutes.")
	case part2 > 0 && part2 < 90:
		fc -= 0.5
	}
	if len(f.linkerUses) >= 4 {
		fc += 0.5
	}
	if wpm > 0 && wpm < 100 {
		improve = append(improve, fmt.Sprintf("Your pace is %.0f words a minute; aim for 120–150 with fewer pauses.", wpm))
	}
	fcB := clampBand(fc, 2, 8)

	lrB, lrC, lrTips := lexicalBand(f, speech.Findings, 0.04)
	graB, graC, graTips, _ := grammarBand(f, speech.Findings)
	improve = append(improve, lrTips...)
	improve = append(improve, graTips...)

	crit := make([]Criterion, 4)
	copy(crit, speakingCriteria)
	crit[0].Band = fcB
	crit[0].Comment = fmt.Sprintf("%.0f words per minute, %d fillers, %d of %d short answers.", wpm, nFill, shortAnswers, answered)
	crit[1].Band, crit[1].Comment = lrB, lrC
	crit[2].Band, crit[2].Comment = graB, graC
	p, pNote := pronunciation(in.SelfPronunciation, fcB, lrB, graB)
	crit[3] = p

	a := finish(&Assessment{
		Engine:       "heuristic",
		Criteria:     crit,
		Improvements: dedupe(improve, 6),
		Corrections:  lintCorrections(speech.Findings, 6),
		Notes:        []string{heuristicNote, pNote, "Speech recognition tidies grammar as it transcribes, so errors are under-counted."},
	})
	a.Summary, a.Strengths = summarise(a.Criteria)
	return a, nil
}

// ── Helpers ────────────────────────────────────────────────────────────

// clampBand rounds to a whole band — criteria are marked in whole bands —
// and keeps it within [lo, hi].
func clampBand(x, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, math.Round(x)))
}

func lintCorrections(findings []lint.Finding, max int) []Correction {
	var out []Correction
	seen := map[string]bool{}
	for _, f := range findings {
		if f.Severity != lint.SevError || f.Match == "" || f.Suggestion == "" || seen[f.Match] {
			continue
		}
		seen[f.Match] = true
		out = append(out, Correction{Original: f.Match, Corrected: f.Suggestion, Explanation: f.Message})
		if len(out) == max {
			break
		}
	}
	return out
}

func dedupe(items []string, max int) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range items {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
		if len(out) == max {
			break
		}
	}
	return out
}

func summarise(c []Criterion) (string, []string) {
	strongest, weakest := c[0], c[0]
	for _, x := range c[1:] {
		if x.Band > strongest.Band {
			strongest = x
		}
		if x.Band < weakest.Band {
			weakest = x
		}
	}
	if strongest.Band == weakest.Band {
		return fmt.Sprintf("An even profile at band %.0f across all four criteria.", strongest.Band), nil
	}
	return fmt.Sprintf("Strongest in %s (%.0f); %s (%.0f) is holding the band down — work on that first.",
			strongest.Name, strongest.Band, weakest.Name, weakest.Band),
		[]string{fmt.Sprintf("%s: %s", strongest.Name, strongest.Comment)}
}
