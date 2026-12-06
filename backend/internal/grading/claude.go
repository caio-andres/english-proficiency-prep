package grading

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/lint"
)

// Claude marks with the Claude Code CLI in print mode. The CLI runs with
// its own login (a Claude subscription costs nothing extra per call),
// isolated from the user's setup: --safe-mode drops CLAUDE.md, skills,
// hooks and plugins, --tools "" removes every tool, and the working
// directory is the temp folder, so the examiner sees only the answer.
type Claude struct {
	Bin     string
	Model   string
	Timeout time.Duration
	// Lang is the language of the comments and advice. Quotations and
	// corrections stay in English whatever it is.
	Lang string
	sem  chan struct{}
}

// NewClaude finds the CLI. It fails when the binary is not on PATH, so
// the caller can fall back to the heuristic at start-up.
func NewClaude(bin, model, lang string) (*Claude, error) {
	if bin == "" {
		bin = "claude"
	}
	path, err := exec.LookPath(bin)
	if err != nil {
		return nil, fmt.Errorf("claude CLI not found: %w", err)
	}
	return &Claude{
		Bin: path, Model: model, Timeout: 4 * time.Minute, Lang: lang,
		// One marking at a time: a burst of saves should queue, not
		// spawn a process each against the same plan limits.
		sem: make(chan struct{}, 1),
	}, nil
}

func (c *Claude) Info() Info { return Info{Engine: "claude", Model: c.Model} }

// modelVerdict is what the examiner returns. The overall band is not in
// it: it is computed from the criteria.
type modelVerdict struct {
	Criteria []struct {
		ID      string  `json:"id"`
		Band    float64 `json:"band"`
		Comment string  `json:"comment"`
	} `json:"criteria"`
	Summary      string       `json:"summary"`
	Strengths    []string     `json:"strengths"`
	Improvements []string     `json:"improvements"`
	Corrections  []Correction `json:"corrections"`
}

func verdictSchema(ids []string) string {
	idEnum, _ := json.Marshal(ids)
	str := `{"type":"string"}`
	list := `{"type":"array","items":{"type":"string"}}`
	return `{"type":"object","additionalProperties":false,` +
		`"required":["criteria","summary","strengths","improvements","corrections"],"properties":{` +
		`"criteria":{"type":"array","minItems":` + fmt.Sprint(len(ids)) + `,"maxItems":` + fmt.Sprint(len(ids)) + `,"items":{` +
		`"type":"object","additionalProperties":false,"required":["id","band","comment"],"properties":{` +
		`"id":{"type":"string","enum":` + string(idEnum) + `},` +
		`"band":{"type":"integer","minimum":0,"maximum":9},"comment":` + str + `}}},` +
		`"summary":` + str + `,"strengths":` + list + `,"improvements":` + list + `,` +
		`"corrections":{"type":"array","items":{"type":"object","additionalProperties":false,` +
		`"required":["original","corrected","explanation"],"properties":{` +
		`"original":` + str + `,"corrected":` + str + `,"explanation":` + str + `}}}}}`
}

const systemPrompt = `You are a certified, senior IELTS examiner marking practice work for a candidate preparing for IELTS Academic. Mark strictly against the official public band descriptors, exactly as on test day: whole bands per criterion, no generosity, no encouragement inflation. A band 7 must meet every band-7 descriptor; when a response sits between two bands, give the lower. Write every comment, summary, strength, improvement and explanation in %s, addressed to the candidate directly. Quotations from the candidate and the "original" and "corrected" fields of corrections are always in English. Return only the structured output.`

func (c *Claude) system() string {
	lang := c.Lang
	if lang == "" {
		lang = "English"
	}
	return fmt.Sprintf(systemPrompt, lang)
}

// ── Writing ────────────────────────────────────────────────────────────

func (c *Claude) Writing(ctx context.Context, in WritingInput) (*Assessment, error) {
	if strings.TrimSpace(in.Answer) == "" {
		return nil, ErrNothingToMark
	}
	crit := writingCriteria[in.Task]
	if crit == nil {
		return nil, fmt.Errorf("unknown task %q", in.Task)
	}

	var b strings.Builder
	if in.Task == lint.Task1 {
		b.WriteString("Mark this IELTS Academic Writing Task 1 response (minimum 150 words, about 20 minutes).\n\n")
		b.WriteString(task1Descriptors)
	} else {
		b.WriteString("Mark this IELTS Academic Writing Task 2 response (minimum 250 words, about 40 minutes).\n\n")
		b.WriteString(task2Descriptors)
	}
	b.WriteString(writingSharedDescriptors)
	b.WriteString(writingRules)

	fmt.Fprintf(&b, "\n## The task\n\n%s\n", strings.TrimSpace(in.Prompt))
	if in.Visual != nil {
		data, _ := json.MarshalIndent(in.Visual, "", "  ")
		fmt.Fprintf(&b, "\nThe visual the candidate was looking at, as data (keyFeatures is the examiner's own list of what a good overview and body should cover):\n```json\n%s\n```\n", data)
	}
	if in.Essay != nil {
		fmt.Fprintf(&b, "\nQuestion type: %s. Required approach: %s\n", in.Essay.Type, in.Essay.Type.Structure())
	}

	fmt.Fprintf(&b, "\n## The candidate's response (%d words, %d paragraphs)\n\n<response>\n%s\n</response>\n",
		in.Report.WordCount, in.Report.Paragraphs, strings.TrimSpace(in.Answer))
	b.WriteString(linterHints(in.Report.Findings))

	ids := make([]string, len(crit))
	for i, x := range crit {
		ids[i] = x.ID
	}
	fmt.Fprintf(&b, "\n## Output\n\nCriteria ids, in order: %s. For each, a whole band and a two- or three-sentence comment that names the descriptor features that decided it, quoting the response. Then: a two-sentence summary; up to 3 strengths; the 3–5 changes that would raise the band most, most valuable first; and up to 8 corrections of real errors, each quoting the original words exactly, with the corrected version and a one-line reason.\n", strings.Join(ids, ", "))

	v, err := c.run(ctx, b.String(), ids)
	if err != nil {
		return nil, err
	}
	return c.assemble(v, crit, nil), nil
}

// ── Speaking ───────────────────────────────────────────────────────────

func (c *Claude) Speaking(ctx context.Context, in SpeakingInput) (*Assessment, error) {
	var t strings.Builder
	words := 0
	for _, a := range in.Answers {
		tr := strings.TrimSpace(a.Transcript)
		if tr == "" {
			continue
		}
		words += len(tokenRe.FindAllString(tr, -1))
		fmt.Fprintf(&t, "\n[Part %d · %ds] Examiner: %s\nCandidate: %s\n", a.Part, a.Seconds, a.Question, tr)
	}
	if words == 0 {
		return nil, ErrNothingToMark
	}

	var b strings.Builder
	b.WriteString("Mark this IELTS Speaking test from its transcript.\n\n")
	b.WriteString(speakingDescriptors)
	b.WriteString(`
## How to read the transcript

- It was produced by browser speech recognition. Recognisers drop fillers and hesitations and tidy grammar, so treat every surviving error as real and do not reward apparent accuracy too readily.
- The seconds after each part number are how long the candidate spoke. Use them, with the word counts, to judge speed, length of turn and whether the Part 2 long turn was sustained (up to 2 minutes).
- You cannot hear the candidate: do not mark Pronunciation. It is handled separately.
`)
	fmt.Fprintf(&b, "\n## Transcript (%d words)\n%s", words, t.String())

	ids := []string{"fluency", "lexical", "grammar"}
	fmt.Fprintf(&b, "\n## Output\n\nCriteria ids, in order: %s. For each, a whole band and a two- or three-sentence comment quoting the candidate. Then: a two-sentence summary; up to 3 strengths; the 3–5 changes that would raise the band most; and up to 8 corrections of real errors, quoting the candidate exactly.\n", strings.Join(ids, ", "))

	v, err := c.run(ctx, b.String(), ids)
	if err != nil {
		return nil, err
	}
	a := c.assemble(v, speakingCriteria[:3], nil)
	p, note := pronunciation(in.SelfPronunciation, a.Criteria[0].Band, a.Criteria[1].Band, a.Criteria[2].Band)
	a.Criteria = append(a.Criteria, p)
	a.Notes = append(a.Notes, note)
	return finish(a), nil
}

// ── Running the CLI ────────────────────────────────────────────────────

type cliResult struct {
	IsError          bool            `json:"is_error"`
	Subtype          string          `json:"subtype"`
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
}

func (c *Claude) run(ctx context.Context, prompt string, ids []string) (*modelVerdict, error) {
	select {
	case c.sem <- struct{}{}:
		defer func() { <-c.sem }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	args := []string{
		"-p",
		"--safe-mode",
		"--tools", "",
		"--strict-mcp-config",
		"--no-session-persistence",
		"--output-format", "json",
		"--system-prompt", c.system(),
		"--json-schema", verdictSchema(ids),
	}
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	cmd.Dir = os.TempDir()
	cmd.Stdin = strings.NewReader(prompt)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("claude CLI timed out after %s", c.Timeout)
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = firstLine(stdout.String())
		}
		return nil, fmt.Errorf("claude CLI: %v: %s", err, msg)
	}

	var res cliResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		return nil, fmt.Errorf("claude CLI: unreadable output: %w", err)
	}
	if res.IsError {
		return nil, fmt.Errorf("claude CLI: %s %s", res.Subtype, firstLine(res.Result))
	}
	raw := res.StructuredOutput
	if len(raw) == 0 {
		raw = json.RawMessage(stripFence(res.Result))
	}
	var v modelVerdict
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("claude CLI: verdict is not valid JSON: %w", err)
	}
	if err := checkVerdict(&v, ids); err != nil {
		return nil, err
	}
	return &v, nil
}

func checkVerdict(v *modelVerdict, ids []string) error {
	got := map[string]bool{}
	for _, c := range v.Criteria {
		if c.Band < 0 || c.Band > 9 {
			return fmt.Errorf("claude CLI: band %v out of range for %s", c.Band, c.ID)
		}
		got[c.ID] = true
	}
	for _, id := range ids {
		if !got[id] {
			return errors.New("claude CLI: verdict is missing criterion " + id)
		}
	}
	return nil
}

// assemble orders the verdict's criteria as the official list does and
// keeps the names ours, whatever order the model used.
func (c *Claude) assemble(v *modelVerdict, crit []Criterion, notes []string) *Assessment {
	byID := map[string]int{}
	for i, x := range v.Criteria {
		byID[x.ID] = i
	}
	out := make([]Criterion, len(crit))
	for i, x := range crit {
		m := v.Criteria[byID[x.ID]]
		out[i] = Criterion{ID: x.ID, Name: x.Name, Band: m.Band, Comment: m.Comment}
	}
	return finish(&Assessment{
		Engine: "claude", Model: c.Model, Criteria: out,
		Summary: v.Summary, Strengths: v.Strengths, Improvements: v.Improvements,
		Corrections: v.Corrections, Notes: notes,
	})
}

func linterHints(findings []lint.Finding) string {
	var b strings.Builder
	n := 0
	for _, f := range findings {
		if f.Severity == lint.SevHint || f.Match == "" {
			continue
		}
		if n == 0 {
			b.WriteString("\nA rule-based checker flagged these spans. It has false positives and misses most errors — confirm each against the text, and find the rest yourself:\n")
		}
		fmt.Fprintf(&b, "- %q — %s\n", f.Match, f.Message)
		if n++; n == 25 {
			break
		}
	}
	return b.String()
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

func stripFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
	}
	return strings.TrimSpace(s)
}
