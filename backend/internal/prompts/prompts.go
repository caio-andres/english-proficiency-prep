// Package prompts holds the practice bank: Task 2 essay questions and
// Task 1 chart sources.
//
// The bank is embedded rather than fetched so a practice session never
// waits on the network — the point of the timer is that it starts the
// moment you sit down.
package prompts

import "math/rand"

// Type classifies a Task 2 question. Answering the wrong type caps the
// score regardless of language quality, so the type travels with the
// prompt and the UI shows it only after the attempt is submitted.
type Type string

const (
	Opinion         Type = "opinion"          // do you agree or disagree?
	Discussion      Type = "discussion"       // discuss both views, give your opinion
	Evaluation      Type = "evaluation"       // do advantages outweigh disadvantages?
	ProblemSolution Type = "problem-solution" // causes and solutions
	TwoPart         Type = "two-part"         // two direct questions, answer both
)

// Structure returns what paragraphs 2 and 3 must do for this type.
func (t Type) Structure() string {
	switch t {
	case Opinion:
		return "Both body paragraphs support your side. Pick one side and hold it."
	case Discussion:
		return "P2 = view A, P3 = view B. Your opinion appears in the introduction and the conclusion."
	case Evaluation:
		return "P2 = advantages, P3 = disadvantages, then a verdict on which wins."
	case ProblemSolution:
		return "P2 = causes, P3 = solutions. Match each solution to a named cause."
	case TwoPart:
		return "P2 answers the first question, P3 the second. Answer both fully — skipping one caps Task Response."
	}
	return ""
}

// Essay is one Task 2 question.
type Essay struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Type     Type   `json:"type"`
	Topic    string `json:"topic"`
	Guidance string `json:"guidance"`
}

// ChartSource is a place to pull a Task 1 chart from, with the kind of
// chart to look for. Deliberately a source rather than a stored image:
// reading an unfamiliar chart is half the skill being practised.
type ChartSource struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	LookFor  string `json:"lookFor"`
	ChartKid string `json:"chartKind"`
}

// Essays is the Task 2 bank, spread across the four question types and
// the topics IELTS actually uses.
var Essays = []Essay{
	{
		ID:       "t2-four-day-week",
		Question: "Some countries are considering a four-day working week with no reduction in pay. Do the benefits of this outweigh the drawbacks?",
		Type:     Evaluation, Topic: "work",
		Guidance: "Name a real trial in a body paragraph. Specific beats safe.",
	},
	{
		ID:       "t2-remote-work-cities",
		Question: "The rise of remote work is causing people to leave large cities. Some see this as positive, others as damaging. Discuss both views and give your own opinion.",
		Type:     Discussion, Topic: "urban life",
	},
	{
		ID:       "t2-university-free",
		Question: "University education should be free for all students. To what extent do you agree or disagree?",
		Type:     Opinion, Topic: "education",
	},
	{
		ID:       "t2-ai-jobs",
		Question: "Artificial intelligence will eliminate more jobs than it creates. To what extent do you agree or disagree?",
		Type:     Opinion, Topic: "technology",
		Guidance: "Resist writing about your own field at length. Examiners reward breadth of example.",
	},
	{
		ID:       "t2-skilled-emigration",
		Question: "Many skilled professionals leave developing countries to work abroad. What are the causes of this trend and what measures could address it?",
		Type:     ProblemSolution, Topic: "work",
	},
	{
		ID:       "t2-screen-time-children",
		Question: "Children today spend too much time on screens. What problems does this cause, and what can parents and schools do about it?",
		Type:     ProblemSolution, Topic: "health",
	},
	{
		ID:       "t2-public-transport-free",
		Question: "Public transport should be free in every major city to reduce pollution. Do the advantages of this policy outweigh the disadvantages?",
		Type:     Evaluation, Topic: "environment",
	},
	{
		ID:       "t2-english-global",
		Question: "Some argue that the dominance of English harms local languages, while others see it as essential for global cooperation. Discuss both views and give your own opinion.",
		Type:     Discussion, Topic: "culture",
	},
	{
		ID:       "t2-retirement-age",
		Question: "Governments should raise the retirement age as life expectancy increases. To what extent do you agree or disagree?",
		Type:     Opinion, Topic: "government policy",
	},
	{
		ID:       "t2-online-degrees",
		Question: "Online degrees are now as valuable as degrees earned on campus. Do you agree or disagree?",
		Type:     Opinion, Topic: "education",
		Guidance: "A topic you have opinions about. Argue the general case, not your own decision.",
	},
	{
		ID:       "t2-housing-crisis",
		Question: "Housing has become unaffordable in many cities. What are the main causes, and what should governments do?",
		Type:     ProblemSolution, Topic: "urban life",
	},
	{
		ID:       "t2-social-media-regulation",
		Question: "Social media platforms should be regulated in the same way as traditional news organisations. To what extent do you agree?",
		Type:     Opinion, Topic: "technology",
	},
	{
		ID:       "t2-living-alone",
		Question: "In many countries, more and more people are choosing to live alone. Why is this happening? Is it a positive or negative development?",
		Type:     TwoPart, Topic: "society",
	},
	{
		ID:       "t2-museum-visitors",
		Question: "Fewer young people visit museums and art galleries than in the past. What are the reasons for this, and how could these places attract a younger audience?",
		Type:     TwoPart, Topic: "culture",
	},
	{
		ID:       "t2-fast-fashion",
		Question: "Clothes are now cheaper than ever, and many people buy new items they rarely wear. Why do people buy so many clothes? What impact does this have on the environment?",
		Type:     TwoPart, Topic: "environment",
		Guidance: "Two questions, two body paragraphs. Do not drift into solutions — none were asked for.",
	},
	{
		ID:       "t2-space-exploration",
		Question: "Some people believe that money spent on space exploration would be better spent on solving problems on Earth. Discuss both views and give your own opinion.",
		Type:     Discussion, Topic: "science",
	},
}

// Charts is the Task 1 source bank. Each entry is a site plus the kind
// of chart worth picking from it.
var Charts = []ChartSource{
	{
		ID: "owid-internet", Name: "Our World in Data — internet access",
		URL:      "https://ourworldindata.org/grapher/share-of-individuals-using-the-internet",
		LookFor:  "Add Brazil, Germany, the Netherlands and India, then set the range to 2000–latest.",
		ChartKid: "line, multi-country",
	},
	{
		ID: "owid-working-hours", Name: "Our World in Data — annual working hours",
		URL:      "https://ourworldindata.org/grapher/annual-working-hours-per-worker",
		LookFor:  "Four countries, 1980 onward. Good practice for a falling trend.",
		ChartKid: "line, multi-country",
	},
	{
		ID: "owid-energy-mix", Name: "Our World in Data — electricity by source",
		URL:      "https://ourworldindata.org/grapher/electricity-prod-source-stacked",
		LookFor:  "One country. Practice for the parts-of-a-whole format.",
		ChartKid: "stacked area",
	},
	{
		ID: "pew-tech", Name: "Pew Research — technology adoption",
		URL:      "https://www.pewresearch.org/internet/",
		LookFor:  "Bar charts with percentages by age group — the closest thing to real IELTS bar charts.",
		ChartKid: "bar, grouped",
	},
	{
		ID: "eurostat-db", Name: "Eurostat database",
		URL:      "https://ec.europa.eu/eurostat/web/main/data/database",
		LookFor:  "Country comparisons that come out as tables. Essential practice: tables appear in the exam.",
		ChartKid: "table",
	},
	{
		ID: "fred-series", Name: "FRED — economic series",
		URL:      "https://fred.stlouisfed.org/",
		LookFor:  "Any series with a clear peak and recovery. Trains 'peaked at … before falling'.",
		ChartKid: "line, single series",
	},
	{
		ID: "ibge-sidra", Name: "IBGE SIDRA",
		URL:      "https://sidra.ibge.gov.br/",
		LookFor:  "Brazilian data you already understand, so the effort goes into the English, not the subject.",
		ChartKid: "table",
	},
}

// RandomEssay returns a random Task 2 prompt, optionally restricted to
// one question type.
func RandomEssay(t Type) Essay {
	pool := Essays
	if t != "" {
		pool = nil
		for _, e := range Essays {
			if e.Type == t {
				pool = append(pool, e)
			}
		}
		if len(pool) == 0 {
			pool = Essays
		}
	}
	return pool[rand.Intn(len(pool))]
}

// RandomChart returns a random Task 1 chart source.
func RandomChart() ChartSource { return Charts[rand.Intn(len(Charts))] }

// EssayByID looks a Task 2 question up by id.
func EssayByID(id string) (Essay, bool) {
	for _, e := range Essays {
		if e.ID == id {
			return e, true
		}
	}
	return Essay{}, false
}
