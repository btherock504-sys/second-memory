package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const idAI = 130
const (
	aSaved = 500 + iota
	aProvider
	aName
	aEndpoint
	aModel
	aKey
	aLimit
	aSave
	aRemove
	aTest
	aScope
	aQuestion
	aReview
	aSend
	aCancel
	aOutput
	aCopy
	aDraft
	aClose
	aStatus
	aClear
	aSettings
	aAssistant
	aFollow
	aConnectionSummary
	aAdvanced
	aShowKey
	aNew
	aActions
	aSetupHint
	aResponseLabel
)

var aiWin uintptr
var aiFields = map[int]uintptr{}
var aiLabels []uintptr
var aiProfiles []aiProfile
var aiLoadOK bool
var aiPending *aiPlan
var aiCancel context.CancelFunc
var aiResults chan aiResult
var aiLastAnswer, aiLastQuestion, aiLastSources, aiLastProvider string
var aiInitial bool
var aiLoadedProfile int
var aiSettingsPage bool
var aiAdvanced bool
var aiKeyVisible bool

type aiPlan struct {
	Profile                   aiProfile
	Prompt, Question, Sources string
}
type aiResult struct {
	Text string
	Err  error
	Test bool
	Plan aiPlan
}

func aiMsg(s string, flags uintptr) uintptr {
	return u("MessageBoxW", aiWin, ptr(w(s)), ptr(w("Second Memory | AI")), flags)
}
func aiStatus(s string)       { setText(aiFields[aStatus], s) }
func aiText(id int, s string) { setText(aiFields[id], strings.ReplaceAll(norm(s), "\n", "\r\n")) }
func aiGet(id int) string     { return strings.TrimSpace(norm(text(aiFields[id]))) }
func aiCombo(id int, values []string, sel int) {
	h := aiFields[id]
	send(h, 0x14b, 0, 0)
	for _, v := range values {
		send(h, 0x143, 0, ptr(w(v)))
	}
	send(h, 0x14e, uintptr(sel), 0)
}
func aiIndex(id int) int { return int(send(aiFields[id], 0x147, 0, 0)) }
func aiRefreshProfiles(sel int) {
	names := []string{"New connection (not saved)"}
	for _, v := range aiProfiles {
		names = append(names, v.Name)
	}
	aiCombo(aSaved, names, sel+1)
	aiLoadedProfile = sel
	if sel >= 0 && sel < len(aiProfiles) {
		prefs.AIProfile = aiProfiles[sel].Name
		rememberPrefs()
	}
}
func aiPopulate(v aiProfile) {
	previousInitial := aiInitial
	aiInitial = true
	defer func() { aiInitial = previousInitial }()
	for k, p := range aiPresets {
		if p.Name == v.Provider {
			send(aiFields[aProvider], 0x14e, uintptr(k), 0)
			break
		}
	}
	aiText(aName, v.Name)
	aiText(aEndpoint, v.Endpoint)
	aiText(aModel, v.Model)
	aiText(aKey, v.Key)
	aiText(aLimit, strconv.Itoa(v.Limit))
	aiAdvanced = aiNeedsAdvanced(v)
	aiKeyVisible = false
	send(aiFields[aKey], 0xcc, 0x25cf, 0)
	aiText(aShowKey, "Show")
	aiInvalidatePlan()
	aiLayout()
}
func aiNewProfile() {
	aiPopulate(aiProfile{Provider: aiPresets[0].Name, Endpoint: aiPresets[0].Endpoint, Limit: 2048})
}
func aiReadProfile() (aiProfile, error) {
	j := aiIndex(aProvider)
	if j < 0 || j >= len(aiPresets) {
		return aiProfile{}, fmt.Errorf("Choose an API provider")
	}
	lim, e := strconv.Atoi(aiGet(aLimit))
	if e != nil {
		return aiProfile{}, fmt.Errorf("Enter a valid output token limit")
	}
	p := aiProfile{Name: aiGet(aName), Provider: aiPresets[j].Name, Endpoint: aiGet(aEndpoint), Model: aiGet(aModel), Key: aiGet(aKey), Limit: lim}
	_, e = aiURL(p)
	return p, e
}
func aiSave() bool {
	if !aiLoadOK {
		aiMsg("Saved connections could not be loaded. Saving is disabled to protect the existing file. You may still use a connection for this session.", 0x30)
		return false
	}
	profile, e := aiReadProfile()
	if e != nil {
		aiMsg(e.Error(), 0x30)
		return false
	}
	profile.Name = aiProfileName(profile.Name, profile.Provider, profile.Model)
	if profile.Name == "" {
		aiMsg("Enter a connection name.", 0x30)
		return false
	}
	idx := -1
	for j, v := range aiProfiles {
		if strings.EqualFold(v.Name, profile.Name) {
			idx = j
			break
		}
	}
	next := append([]aiProfile(nil), aiProfiles...)
	if idx >= 0 {
		// An ordinary edit of the selected connection does not need a redundant
		// overwrite dialog; collisions with another named profile still do.
		if idx != aiLoadedProfile && aiMsg("Replace saved connection '"+next[idx].Name+"'?", 4|0x20) != IDYES {
			return false
		}
		next[idx] = profile
	} else {
		if len(next) >= 40 {
			aiMsg("You already have 40 connections. Remove an unused connection first.", 0x30)
			return false
		}
		idx = len(next)
		next = append(next, profile)
	}
	if e = saveAIProfiles(next); e != nil {
		aiMsg(e.Error(), 0x10)
		return false
	}
	aiProfiles = next
	aiInitial = true
	aiText(aName, profile.Name)
	aiRefreshProfiles(idx)
	aiInitial = false
	aiInvalidatePlan()
	aiStatus("Connection saved on this PC. Type a question to begin.")
	return true
}

func aiRemove() {
	j := aiLoadedProfile
	if j < 0 || j >= len(aiProfiles) {
		aiStatus("Select a saved profile to remove.")
		return
	}
	if aiMsg("Remove saved profile '"+aiProfiles[j].Name+"' from this PC? This does not revoke the provider key.", 4|0x20) != IDYES {
		return
	}
	next := append([]aiProfile(nil), aiProfiles[:j]...)
	next = append(next, aiProfiles[j+1:]...)
	if e := saveAIProfiles(next); e != nil {
		aiMsg(e.Error(), 0x10)
		return
	}
	aiProfiles = next
	aiRefreshProfiles(-1)
	aiNewProfile()
	aiStatus("Profile removed.")
}
func aiInvalidatePlan() {
	if aiPending != nil && aiFields[aStatus] != 0 {
		aiStatus("Your request changed. Review it again before sending.")
	}
	aiPending = nil
	aiUpdateActions()
}

func aiUpdateActions() {
	if aiWin == 0 || aiFields[aSend] == 0 {
		return
	}
	state := aiActionsFor(aiGet(aQuestion), aiPending != nil, aiCancel != nil, aiLastAnswer != "")
	aiText(aSend, state.Label)
	u("EnableWindow", aiFields[aSend], boolUint(state.CanSend))
	u("EnableWindow", aiFields[aDraft], boolUint(state.CanSaveAnswer))
	u("EnableWindow", aiFields[aCopy], boolUint(state.CanSaveAnswer))
	u("EnableWindow", aiFields[aRemove], boolUint(aiCancel == nil && aiLoadedProfile >= 0 && aiLoadOK))
	u("EnableWindow", aiFields[aSave], boolUint(aiCancel == nil && aiLoadOK))
}

func boolUint(v bool) uintptr {
	if v {
		return 1
	}
	return 0
}

func aiReview() {
	p, e := aiReadProfile()
	if e != nil {
		aiMsg(e.Error(), 0x30)
		return
	}
	q := aiGet(aQuestion)
	if q == "" || len([]rune(q)) > 6000 {
		aiMsg("Enter a question between 1 and 6000 characters.", 0x30)
		return
	}
	var selected []Note
	var scanSummary string
	switch aiIndex(aScope) {
	case 1:
		if currentPath == "" && strings.TrimSpace(editorText()) == "" {
			aiMsg("Open or write a note first.", 0x30)
			return
		}
		selected = []Note{{Title: text(title), Text: editorText()}}
	case 2:
		selected = aiRelevant(ns, q)
	case 3:
		hits, report, err := searchMemory(root, q, 5)
		if err != nil {
			aiMsg(err.Error(), 0x30)
			return
		}
		selected = memoryNotes(hits)
		scanSummary = fmt.Sprintf("Local search: %d files read; %d unsupported/oversize; %d excluded entries; %d unreadable. Limit reached: %t. %d matching excerpts.\n\n", report.Scanned, report.Skipped, report.Excluded, report.Failed, report.Limited, len(hits))
	}
	prompt, sources := aiPrompt(q, selected)
	if send(aiFields[aFollow], 0xf0, 0, 0) == 1 && aiLastAnswer != "" {
		prompt += "\n\nPREVIOUS EXCHANGE (explicitly included; prior answer is not verified evidence):\nQuestion: " + clipRunes(aiLastQuestion, 3000) + "\nAnswer: " + clipRunes(aiLastAnswer, 6000)
	}
	aiPending = &aiPlan{p, prompt, q, sources}
	endpoint, _ := aiURL(p)
	aiText(aOutput, "REVIEW BEFORE SENDING\n"+scanSummary+"Sending shares this request with your provider. Charges and data-retention policies may apply.\n\nDestination: "+endpoint+"\nModel: "+p.Model+"\nOutput token limit: "+strconv.Itoa(p.Limit)+"\n\nSYSTEM INSTRUCTIONS:\n"+aiSystem+"\n\n"+prompt)
	u("EnableWindow", aiFields[aSend], 1)
	aiText(aResponseLabel, "Review · nothing has been sent")
	aiStatus("Read the destination and shared text above, then choose Send to provider.")
	aiUpdateActions()
	u("SetFocus", aiFields[aOutput])
	send(aiFields[aOutput], 0xb1, 0, 0)
}
func aiSetBusy(on bool) {
	for _, id := range []int{aSaved, aProvider, aName, aEndpoint, aModel, aKey, aLimit, aSave, aRemove, aTest, aScope, aQuestion, aReview, aCopy, aDraft, aClear, aSettings, aAssistant, aFollow, aAdvanced, aShowKey, aNew, aActions} {
		u("EnableWindow", aiFields[id], boolUint(!on))
	}
	u("EnableWindow", aiFields[aCancel], boolUint(on))
	aiUpdateActions()
	aiLayout()
}

func aiStart(plan aiPlan, test bool) {
	if aiCancel != nil {
		return
	}
	endpoint, e := aiURL(plan.Profile)
	if e != nil {
		aiMsg(e.Error(), 0x30)
		return
	}
	if test {
		detail := "Send a small test prompt (no note content) to:\n" + endpoint + "\n\nThe provider may charge for this request."
		if aiMsg(detail, 4|0x20) != IDYES {
			return
		}
	}
	aiKeyVisible = false
	send(aiFields[aKey], 0xcc, 0x25cf, 0)
	aiText(aShowKey, "Show")
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	aiCancel = cancel
	aiResults = make(chan aiResult, 1)
	ch := aiResults
	aiInvalidatePlan()
	aiSetBusy(true)
	aiStatus("Waiting for a response. Stop cancels this request.")
	u("SetTimer", aiWin, 1, 100, 0)
	go func() { s, e := aiCall(ctx, aiClient(), plan.Profile, plan.Prompt); ch <- aiResult{s, e, test, plan} }()
}
func aiPoll() {
	if aiResults == nil {
		return
	}
	select {
	case r := <-aiResults:
		u("KillTimer", aiWin, 1)
		if aiCancel != nil {
			aiCancel()
		}
		aiCancel = nil
		aiResults = nil
		aiSetBusy(false)
		if r.Err != nil {
			aiStatus(r.Err.Error())
			if !r.Test {
				aiText(aOutput, "The request did not finish.\n\n"+r.Err.Error()+"\n\nYour notes have not been changed.")
				aiText(aResponseLabel, "Request not completed")
			}
			return
		}
		if r.Test {
			aiStatus("Connected successfully. Save & chat to use this connection.")
			return
		}
		aiLastAnswer = r.Text
		aiLastQuestion = r.Plan.Question
		aiLastSources = r.Plan.Sources
		aiLastProvider = r.Plan.Profile.Provider + " / " + r.Plan.Profile.Model
		aiText(aOutput, "ANSWER · "+aiLastProvider+"\n\n"+r.Text+"\n\nSOURCE EXCERPTS PROVIDED\n"+sourceDisplay(r.Plan.Sources))
		aiText(aResponseLabel, "Answer")
		aiStatus("Answer received. Check important claims before saving.")
		aiUpdateActions()
	default:
	}
}
func sourceDisplay(s string) string {
	if s == "" {
		return "None"
	}
	return s
}
func aiMakeDraft() {
	if aiLastAnswer == "" {
		aiStatus("Send a question first.")
		return
	}
	if dirty() {
		aiMsg("Your editor has unsaved changes. Copy the last answer, then close AI and save or discard the editor draft before creating a new note.", 0x30)
		return
	}
	if !aiDiscardConnection() {
		return
	}
	body := "# AI conversation\n\nProvider: " + aiLastProvider + "\n\n## Question\n" + aiLastQuestion + "\n\n## Answer (AI-generated; verify before use)\n" + aiLastAnswer + "\n\n## Source excerpts provided\n" + sourceDisplay(aiLastSources) + "\n"
	aiClose()
	openTemplate("AI conversation - "+time.Now().Format("2006-01-02 150405"), body)
}
func aiClose() {
	if aiWin == 0 {
		return
	}
	if aiCancel != nil {
		aiCancel()
		aiCancel = nil
	}
	aiResults = nil
	aiPending = nil
	u("KillTimer", aiWin, 1)
	h := aiWin
	aiWin = 0
	u("EnableWindow", hwnd, 1)
	u("DestroyWindow", h)
	aiFields = map[int]uintptr{}
	aiLabels = nil
	aiProfiles = nil
	aiLastAnswer = ""
	aiLastQuestion = ""
	aiLastSources = ""
	aiLastProvider = ""
	u("SetActiveWindow", hwnd)
	u("SetFocus", controls[idAI])
}
func aiPage(settings bool) {
	aiSettingsPage = settings
	aiKeyVisible = false
	send(aiFields[aKey], 0xcc, 0x25cf, 0)
	aiText(aShowKey, "Show")
	aiLayout()
	if settings {
		u("SetFocus", aiFields[aProvider])
	} else {
		u("SetFocus", aiFields[aQuestion])
	}
}
func aiLayout() {
	if aiWin == 0 || len(aiLabels) < 11 || aiFields[aClose] == 0 {
		return
	}
	var r Rect
	u("GetClientRect", aiWin, p(unsafe.Pointer(&r)))
	ww, hh := int(r.R)*96/dpi, int(r.B)*96/dpi
	z := aiVerticalLayout(hh)
	pad := 20
	full := ww - 2*pad
	half := (full - 16) / 2
	right := pad + half + 16
	move(aiLabels[0], pad, z.Title, full, 30)
	show(aiLabels[1], !z.Compact)
	move(aiLabels[1], pad, 51, full, 20)
	move(aiFields[aAssistant], pad, z.Tabs, 100, 30)
	move(aiFields[aSettings], pad+108, z.Tabs, 134, 30)

	for k := 2; k <= 10; k++ {
		show(aiLabels[k], false)
	}
	show(aiLabels[2], true)
	for _, id := range []int{aSaved, aProvider, aName, aEndpoint, aModel, aKey, aLimit, aSave, aRemove, aTest, aScope, aQuestion, aReview, aSend, aFollow, aCopy, aDraft, aClear, aConnectionSummary, aAdvanced, aShowKey, aNew, aActions, aSetupHint, aResponseLabel, aOutput, aClose, aCancel} {
		show(aiFields[id], false)
	}
	show(aiFields[aSaved], true)
	move(aiLabels[2], pad, z.ConnectionLabel, full, 18)
	move(aiFields[aStatus], pad, z.Status, full, z.StatusH)
	show(aiFields[aStatus], true)
	if aiSettingsPage {
		for _, k := range []int{3, 5, 7} {
			show(aiLabels[k], true)
		}
		for _, id := range []int{aProvider, aModel, aKey, aSave, aRemove, aTest, aAdvanced, aShowKey, aNew, aSetupHint, aClose} {
			show(aiFields[id], true)
		}
		move(aiFields[aSaved], pad, z.ConnectionInput, full-104, 260)
		move(aiFields[aNew], ww-pad-96, z.ConnectionInput-2, 96, 30)
		move(aiLabels[3], pad, z.ProviderLabel, half, 18)
		move(aiLabels[5], right, z.ProviderLabel, half, 18)
		move(aiFields[aProvider], pad, z.ProviderInput, half, 290)
		move(aiFields[aModel], right, z.ProviderInput, half, z.InputH)
		move(aiLabels[7], pad, z.KeyLabel, full, 18)
		move(aiFields[aKey], pad, z.KeyInput, full-82, z.InputH)
		move(aiFields[aShowKey], ww-pad-74, z.KeyInput-1, 74, z.InputH+2)
		move(aiFields[aAdvanced], pad, z.Advanced, 178, 30)
		aiText(aAdvanced, "Advanced options  ▾")
		if aiAdvanced {
			aiText(aAdvanced, "Advanced options  ▴")
			for _, k := range []int{4, 6, 8} {
				show(aiLabels[k], true)
			}
			for _, id := range []int{aName, aEndpoint, aLimit} {
				show(aiFields[id], true)
			}
			move(aiLabels[4], pad, z.NameLabel, half, 18)
			move(aiFields[aName], pad, z.NameInput, half, z.InputH)
			move(aiLabels[8], right, z.NameLabel, half, 18)
			move(aiFields[aLimit], right, z.NameInput, half, z.InputH)
			move(aiLabels[6], pad, z.EndpointLabel, full, 18)
			move(aiFields[aEndpoint], pad, z.EndpointInput, full, z.InputH)
			show(aiFields[aSetupHint], hh >= 670)
			move(aiFields[aSetupHint], pad, 510, full, max(28, hh-620))
		} else {
			move(aiFields[aSetupHint], pad, z.Advanced+46, full, max(32, z.Footer-z.Advanced-58))
		}
		aiText(aSetupHint, "Use the model ID supplied by your provider.\nYour key is saved with Windows user encryption.\nCloud requests may incur provider charges.")
		bw := (full - 24) / 4
		for j, id := range []int{aSave, aTest, aRemove, aClose} {
			move(aiFields[id], pad+j*(bw+8), z.Footer, bw, z.ButtonH)
		}
		if aiCancel != nil {
			show(aiFields[aCancel], true)
			show(aiFields[aClose], false)
			move(aiFields[aCancel], pad+3*(bw+8), z.Footer, bw, z.ButtonH)
		}
	} else {
		for _, k := range []int{9, 10} {
			show(aiLabels[k], true)
		}
		for _, id := range []int{aScope, aQuestion, aSend, aFollow, aDraft, aActions, aOutput, aResponseLabel} {
			show(aiFields[id], true)
		}
		move(aiFields[aSaved], pad, z.ConnectionInput, full, 260)
		move(aiLabels[9], pad, z.ShareLabel, 114, 22)
		move(aiFields[aScope], pad+122, z.ShareInput, full-122, 160)
		move(aiFields[aFollow], pad, z.Follow, full, 24)
		move(aiFields[aResponseLabel], pad, z.AnswerLabel, full, 22)
		move(aiFields[aOutput], pad, z.AnswerTop, full, max(40, z.AnswerH))
		move(aiLabels[10], pad, z.QuestionLabel, full, 18)
		move(aiFields[aQuestion], pad, z.QuestionTop, full, z.QuestionH)
		move(aiFields[aSend], pad, z.Footer, 158, z.ButtonH)
		show(aiFields[aCancel], aiCancel != nil)
		move(aiFields[aCancel], pad+166, z.Footer, 76, z.ButtonH)
		move(aiFields[aDraft], ww-pad-204, z.Footer, 120, z.ButtonH)
		move(aiFields[aActions], ww-pad-76, z.Footer, 76, z.ButtonH)
	}
	u("InvalidateRect", aiWin, 0, 1)
}

func aiProc(h uintptr, m uint32, wv, lv uintptr) uintptr {
	switch m {
	case 0x24:
		type mm struct{ Reserved, MaxSize, MaxPos, MinTrack, MaxTrack Point }
		v := (*mm)(unsafe.Pointer(lv))
		v.MinTrack = Point{int32(scale(660)), int32(scale(540))}
		return 0
	case WM_SIZE:
		aiLayout()
		return 0
	case WM_COMMAND:
		id, code := int(wv&0xffff), int(wv>>16&0xffff)
		if aiInitial {
			return 0
		}
		switch id {
		case aSettings:
			aiPage(true)
		case aAssistant:
			aiPage(false)
		case aAdvanced:
			aiAdvanced = !aiAdvanced
			aiLayout()
		case aShowKey:
			aiKeyVisible = !aiKeyVisible
			character := uintptr(0x25cf)
			label := "Show"
			if aiKeyVisible {
				character = 0
				label = "Hide"
			}
			send(aiFields[aKey], 0xcc, character, 0)
			aiText(aShowKey, label)
			u("InvalidateRect", aiFields[aKey], 0, 1)
		case aNew:
			if !aiDiscardConnection() {
				return 0
			}
			aiInitial = true
			aiRefreshProfiles(-1)
			aiNewProfile()
			aiInitial = false
			aiPage(true)
			aiStatus("Choose a provider, then enter your model and API key.")
		case aActions:
			aiActionsMenu()
		case aFollow:
			aiInvalidatePlan()
		case aSaved:
			if code == 1 {
				idx := aiIndex(aSaved) - 1
				if !aiDiscardConnection() {
					send(aiFields[aSaved], 0x14e, uintptr(aiLoadedProfile+1), 0)
					return 0
				}
				aiLoadedProfile = idx
				if idx >= 0 && idx < len(aiProfiles) {
					aiPopulate(aiProfiles[idx])
				} else {
					aiNewProfile()
				}
				if idx >= 0 && idx < len(aiProfiles) {
					prefs.AIProfile = aiProfiles[idx].Name
					rememberPrefs()
				}
				if idx < 0 {
					aiPage(true)
				} else {
					aiLayout()
				}
				aiStatus("Connection selected. Review each request before sending.")
			}
		case aProvider:
			if code == 1 {
				j := aiIndex(aProvider)
				if j >= 0 && j < len(aiPresets) {
					aiInitial = true
					aiText(aEndpoint, aiPresets[j].Endpoint)
					aiText(aKey, "")
					aiText(aModel, "")
					aiInitial = false
				}
				aiAdvanced = j >= 0 && j < len(aiPresets) && aiPresets[j].Endpoint == ""
				aiInvalidatePlan()
				aiLayout()
			}
		case aName, aEndpoint, aKey, aModel, aLimit, aQuestion:
			if code == EN_CHANGE {
				aiInvalidatePlan()
			}
		case aScope:
			if code == 1 {
				aiInvalidatePlan()
			}
		case aSave:
			if aiSave() {
				aiPage(false)
			}
		case aRemove:
			aiRemove()
		case aTest:
			p, e := aiReadProfile()
			if e != nil {
				aiMsg(e.Error(), 0x30)
			} else {
				p.Limit = min(p.Limit, 1024)
				aiStart(aiPlan{Profile: p, Prompt: "Reply with OK."}, true)
			}
		case aReview:
			aiReview()
		case aSend:
			if aiCancel != nil {
				return 0
			}
			if aiPending != nil {
				aiStart(*aiPending, false)
			} else {
				aiReview()
			}
		case aCancel:
			if aiCancel != nil {
				aiCancel()
				aiStatus("Cancelling request…")
			}
		case aCopy:
			if aiLastAnswer != "" {
				clipboard(aiLastAnswer)
				aiStatus("Last answer copied.")
			}
		case aDraft:
			aiMakeDraft()
		case aClear:
			aiInvalidatePlan()
			aiLastAnswer = ""
			aiLastQuestion = ""
			aiLastSources = ""
			aiLastProvider = ""
			send(aiFields[aFollow], 0xf1, 0, 0)
			aiText(aQuestion, "")
			aiText(aOutput, "")
			aiText(aResponseLabel, "Answer")
			aiStatus("Chat cleared. Your notes and saved connections are unchanged.")
			aiUpdateActions()
			u("SetFocus", aiFields[aQuestion])
		case aClose:
			if aiDiscardConnection() {
				aiClose()
			}
		}
		return 0
	case 0x113:
		aiPoll()
		return 0
	case 0x2b:
		drawItem((*DrawItem)(unsafe.Pointer(lv)))
		return 1
	case WM_CTLCOLOREDIT, WM_CTLCOLORSTATIC, WM_CTLCOLORLISTBOX, 0x135:
		bg, _, fg, _ := colors()
		if lv == aiFields[aOutput] || m == WM_CTLCOLOREDIT || m == WM_CTLCOLORLISTBOX {
			g("SetTextColor", wv, fg)
			g("SetBkColor", wv, raisedColor())
			return searchBrush
		}
		g("SetTextColor", wv, fg)
		g("SetBkColor", wv, bg)
		return bgBrush
	case WM_ERASEBKGND:
		var r Rect
		u("GetClientRect", h, p(unsafe.Pointer(&r)))
		u("FillRect", wv, p(unsafe.Pointer(&r)), bgBrush)
		return 1
	case WM_CLOSE:
		if aiDiscardConnection() {
			aiClose()
		}
		return 0
	}
	return u("DefWindowProcW", h, uintptr(m), wv, lv)
}
func openAI() {
	if aiWin != 0 {
		u("SetForegroundWindow", aiWin)
		return
	}
	aiInitial = true
	aiFields = map[int]uintptr{}
	aiLabels = nil
	aiLastAnswer = ""
	aiLastQuestion = ""
	aiLastSources = ""
	aiPending = nil
	var work Rect
	u("SystemParametersInfoW", 0x30, 0, p(unsafe.Pointer(&work)), 0)
	ww := min(scale(820), int(work.R-work.L))
	hh := min(scale(800), int(work.B-work.T))
	aiWin = u("CreateWindowExW", 0x10000, ptr(w("SecondMemoryAI")), ptr(w("Second Memory  |  AI assistant")), 0x00cf0000|0x02000000, i(int(work.L)+max(0, (int(work.R-work.L)-ww)/2)), i(int(work.T)+max(0, (int(work.B-work.T)-hh)/2)), i(ww), i(hh), hwnd, 0, call(kernel, "GetModuleHandleW", 0), 0)
	if aiWin == 0 {
		aiInitial = false
		msg("Could not open AI window.", 0x10)
		return
	}
	u("EnableWindow", hwnd, 0)
	v := int32(0)
	if dark {
		v = 1
	}
	if dwm.NewProc("DwmSetWindowAttribute").Find() == nil {
		call(dwm, "DwmSetWindowAttribute", aiWin, 20, p(unsafe.Pointer(&v)), 4)
	}
	for k, label := range []string{"AI assistant", "Choose what to share. Review every request before sending.", "Connection", "Provider", "Connection name (optional)", "Model ID", "Full API endpoint", "API key", "Maximum output tokens", "Share with AI", "Your question"} {
		h := create("STATIC", label, 0, 0, aiWin)
		if k == 0 {
			send(h, WM_SETFONT, brandFont, 1)
		} else if k == 1 {
			send(h, WM_SETFONT, smallFont, 1)
		}
		aiLabels = append(aiLabels, h)
	}
	for _, id := range []int{aSaved, aProvider, aScope} {
		aiFields[id] = create("COMBOBOX", "", WS_TABSTOP|WS_VSCROLL|3, id, aiWin)
	}
	for _, id := range []int{aName, aEndpoint, aModel, aKey, aLimit} {
		style := uint32(WS_TABSTOP | 128 | WS_BORDER)
		if id == aKey {
			style |= 0x20
		}
		aiFields[id] = create("EDIT", "", style, id, aiWin)
		send(aiFields[id], 0xc5, 8192, 0)
	}
	for _, id := range []int{aQuestion, aOutput} {
		style := uint32(WS_TABSTOP | WS_VSCROLL | WS_BORDER | ES_MULTILINE | ES_AUTOVSCROLL | ES_WANTRETURN)
		if id == aOutput {
			style |= 0x800
		}
		aiFields[id] = create("EDIT", "", style, id, aiWin)
		send(aiFields[id], 0xc5, 0x7ffffffe, 0)
		margin := uintptr(scale(7))
		send(aiFields[id], 0xd3, 3, margin|margin<<16)
	}
	for _, b := range []struct {
		id int
		s  string
	}{{aSave, "Save & chat"}, {aRemove, "Remove"}, {aTest, "Test connection"}, {aReview, "Review request"}, {aSend, "Review request"}, {aCancel, "Stop"}, {aCopy, "Copy answer"}, {aDraft, "Save as note"}, {aClear, "Clear chat"}, {aClose, "Done"}, {aSettings, "Connections"}, {aAssistant, "Chat"}, {aAdvanced, "Advanced options  ▾"}, {aShowKey, "Show"}, {aNew, "+ New"}, {aActions, "More  ▾"}} {
		aiFields[b.id] = create("BUTTON", b.s, WS_TABSTOP|0xb, b.id, aiWin)
	}
	aiFields[aFollow] = create("BUTTON", "Include the previous question and answer", WS_TABSTOP|3, aFollow, aiWin)
	aiFields[aConnectionSummary] = create("STATIC", "", 0x4000, aConnectionSummary, aiWin)
	aiFields[aSetupHint] = create("STATIC", "", 0, 0, aiWin)
	send(aiFields[aSetupHint], WM_SETFONT, smallFont, 1)
	aiFields[aResponseLabel] = create("STATIC", "Answer", 0, 0, aiWin)
	aiFields[aStatus] = create("STATIC", "", 0, 0, aiWin)
	send(aiFields[aStatus], WM_SETFONT, smallFont, 1)
	var names []string
	for _, p := range aiPresets {
		names = append(names, p.Name)
	}
	aiCombo(aProvider, names, 0)
	aiCombo(aScope, []string{"Nothing — just my question", "The current note (including unsaved text)", "Matching saved notes (up to 5)", "Search vault files (up to 5 excerpts)"}, 0)
	var e error
	aiProfiles, e = loadAIProfiles()
	aiLoadOK = e == nil
	idx := -1
	if len(aiProfiles) > 0 {
		idx = 0
		for j, v := range aiProfiles {
			if strings.EqualFold(v.Name, prefs.AIProfile) {
				idx = j
				break
			}
		}
	}
	aiRefreshProfiles(idx)
	if idx >= 0 {
		aiPopulate(aiProfiles[idx])
	} else {
		aiNewProfile()
	}
	aiInitial = false
	aiSetBusy(false)
	aiSettingsPage = idx < 0
	aiText(aOutput, "Your answer will appear here.\n\nWrite a question below, then choose Review request.\n\nNo notes are shared unless you select them in Share with AI. The assistant cannot edit or delete your notes.")
	aiText(aResponseLabel, "Answer")
	send(aiFields[aModel], 0x1501, 1, ptr(w("Model ID from your provider")))
	send(aiFields[aKey], 0x1501, 1, ptr(w("Paste your API key")))
	send(aiFields[aName], 0x1501, 1, ptr(w("Created automatically when left blank")))
	aiStatus("Ready · API calls may incur provider charges.")
	if e != nil {
		aiStatus("Saved profiles could not be loaded; session-only connections are available.")
	}
	aiLayout()
	u("ShowWindow", aiWin, 5)
	u("UpdateWindow", aiWin)
	if aiSettingsPage {
		u("SetFocus", aiFields[aProvider])
	} else {
		u("SetFocus", aiFields[aQuestion])
	}
}
func registerAI() { register("SecondMemoryAI", syscall.NewCallback(aiProc)) }
func aiHandleMessage(m *Msg) bool {
	if aiWin == 0 {
		return false
	}
	if m.H != aiWin && u("IsChild", aiWin, m.H) == 0 {
		return false
	}
	if m.M == 0x100 && m.W == 27 {
		if aiDiscardConnection() {
			aiClose()
		}
		return true
	}
	if m.M == 0x100 && (m.W == 13 || m.W == 32) && aiIsButton(m.H) {
		send(aiWin, WM_COMMAND, u("GetDlgCtrlID", m.H), m.H)
		return true
	}
	if m.M == 0x100 && m.W == 13 && u("GetKeyState", 0x11)&0x8000 != 0 && !aiSettingsPage && aiCancel == nil {
		send(aiWin, WM_COMMAND, aSend, 0)
		return true
	}
	if m.M == 0x100 && m.W == 9 {
		if focusNextControl(aiTabOrder(), u("GetKeyState", 0x10)&0x8000 != 0) {
			return true
		}
	}
	u("TranslateMessage", p(unsafe.Pointer(m)))
	u("DispatchMessageW", p(unsafe.Pointer(m)))
	return true
}

// Replacing a filled-in connection should never silently discard a pasted key.
func aiDiscardConnection() bool {
	if aiGet(aKey) == "" && aiGet(aModel) == "" && aiGet(aName) == "" {
		return true
	}
	profile, _ := aiReadProfile()
	if aiLoadedProfile >= 0 && aiLoadedProfile < len(aiProfiles) && profile == aiProfiles[aiLoadedProfile] {
		return true
	}
	return aiMsg("This connection has unsaved changes. Discard those changes?\n\nChoose No to return and use Save & chat first.", 4|0x20) == IDYES
}

func aiIsButton(h uintptr) bool {
	for _, id := range []int{aSave, aRemove, aTest, aReview, aSend, aCancel, aCopy, aDraft, aClear, aClose, aSettings, aAssistant, aAdvanced, aShowKey, aNew, aActions} {
		if aiFields[id] == h && u("IsWindowVisible", h) != 0 && u("IsWindowEnabled", h) != 0 {
			return true
		}
	}
	return false
}

func aiActionsMenu() {
	menu := u("CreatePopupMenu")
	if menu == 0 {
		return
	}
	defer u("DestroyMenu", menu)
	flags := uintptr(0)
	if aiLastAnswer == "" || aiPending != nil {
		flags = 1
	}
	u("AppendMenuW", menu, flags, aCopy, ptr(w("Copy answer")))
	u("AppendMenuW", menu, 0, aClear, ptr(w("Clear this chat")))
	var r Rect
	u("GetWindowRect", aiFields[aActions], p(unsafe.Pointer(&r)))
	id := u("TrackPopupMenu", menu, 0x100|0x2, i(int(r.L)), i(int(r.B)+4), 0, aiWin, 0)
	if id != 0 {
		send(aiWin, WM_COMMAND, id, 0)
	}
}
