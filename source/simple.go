package main

import "strings"

// Keep presentation defaults independent of the platform so they are testable.
const (
	homeOverview = iota
	homeTasks
	homeCalendar
	homeTemplates
)

func validHomeSection(section int) int {
	if section < homeOverview || section > homeTemplates {
		return homeOverview
	}
	return section
}

func aiProfileName(name, provider, model string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = strings.TrimSpace(provider + " · " + model)
	}
	r := []rune(name)
	if len(r) > 80 {
		name = string(r[:80])
	}
	return name
}

func aiNeedsAdvanced(p aiProfile) bool {
	preset, ok := aiPresetFor(p.Provider)
	return !ok || preset.Endpoint == "" || strings.TrimSpace(p.Endpoint) != preset.Endpoint || p.Limit != 2048
}

// A single reading column for the home pages; templates use two columns only
// when each card can accommodate a readable title and description.
func simpleHomeColumns(width int) (content, columns int) {
	content = bound(width-48, 240, 820)
	columns = 1
	if content >= 520 {
		columns = 2
	}
	return
}

type aiVerticalGeometry struct {
	Compact                                                         bool
	Title, Tabs, ConnectionLabel, ConnectionInput                   int
	ProviderLabel, ProviderInput, KeyLabel, KeyInput                int
	Advanced, NameLabel, NameInput, EndpointLabel, EndpointInput    int
	InputH, ButtonH, Footer, Status, StatusH                        int
	ShareLabel, ShareInput, Follow, AnswerLabel, AnswerTop, AnswerH int
	QuestionLabel, QuestionTop, QuestionH                           int
}

func aiVerticalLayout(height int) aiVerticalGeometry {
	z := aiVerticalGeometry{
		Title: 16, Tabs: 80, ConnectionLabel: 125, ConnectionInput: 147,
		ProviderLabel: 190, ProviderInput: 212, KeyLabel: 257, KeyInput: 279,
		Advanced: 326, NameLabel: 373, NameInput: 395, EndpointLabel: 441, EndpointInput: 463,
		InputH: 30, ButtonH: 36, Footer: height - 100, Status: height - 54, StatusH: 46,
		ShareLabel: 191, ShareInput: 187, Follow: 222, AnswerLabel: 260, AnswerTop: 286,
		QuestionLabel: height - 218, QuestionTop: height - 194, QuestionH: 78,
	}
	if height < 640 {
		z = aiVerticalGeometry{
			Compact: true, Title: 12, Tabs: 48, ConnectionLabel: 90, ConnectionInput: 108,
			ProviderLabel: 144, ProviderInput: 162, KeyLabel: 198, KeyInput: 216,
			Advanced: 254, NameLabel: 292, NameInput: 310, EndpointLabel: 346, EndpointInput: 364,
			InputH: 26, ButtonH: 32, Footer: height - 82, Status: height - 38, StatusH: 32,
			ShareLabel: 148, ShareInput: 144, Follow: 182, AnswerLabel: 214, AnswerTop: 240,
			QuestionLabel: height - 180, QuestionTop: height - 160, QuestionH: 66,
		}
	}
	z.AnswerH = z.QuestionLabel - z.AnswerTop - 18
	return z
}

type aiActionState struct {
	Label                  string
	CanSend, CanSaveAnswer bool
}

func aiActionsFor(question string, reviewed, busy, hasAnswer bool) aiActionState {
	state := aiActionState{Label: "Review request", CanSend: strings.TrimSpace(question) != "", CanSaveAnswer: hasAnswer && !reviewed}
	if reviewed {
		state.Label = "Send to provider"
	}
	if busy {
		state.Label = "Waiting…"
		state.CanSend = false
		state.CanSaveAnswer = false
	}
	return state
}
