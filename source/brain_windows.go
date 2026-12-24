package main

import "time"

const (
	idCapture = 480 + iota
	idCaptureTask
	idInbox
	idReviewNotes
	idMarkCapture
)

var recentNotes, reviewNotes []int

func refreshBrain() {
	recentNotes = recentNoteIndices(root, ns)
	reviewNotes = unlinkedNoteIndices(ns, edges)
}
func inboxCount() int {
	count := 0
	for _, n := range ns {
		if inboxNote(n) {
			count++
		}
	}
	return count
}
func captureQuick(task bool) {
	if root == "" {
		msg("Open a writable vault first.", 0x30)
		return
	}
	mode := "capture"
	if task {
		mode = "capture-task"
	}
	if path, ok := runNoteDialog(mode, ""); ok {
		if e := reload(); e != nil {
			fail(e)
			return
		}
		// Do not open the captured note: keep the current editor draft intact.
		stat("Captured to " + path)
		invalidateDashboard()
	}
}
func openBrainReview(mode string) {
	if name, ok := runNoteDialog(mode, ""); ok {
		if j := findNote(ns, name); j >= 0 {
			openNote(j)
		}
	}
}
func captureInDialog() {
	path, e := captureNote(root, norm(text(ndInput)), ndMode == "capture-task", time.Now())
	if e != nil {
		u("MessageBoxW", noteDialog, ptr(w(e.Error())), ptr(w("Could not capture")), 0x30)
		return
	}
	ndResult, ndAccepted = path, true
	u("DestroyWindow", noteDialog)
}

func markCurrentCapture() {
	if current < 0 || current >= len(ns) || !captureFolderNote(ns[current]) {
		return
	}
	if dirty() {
		msg("Save the current note before changing its review status.", 0x30)
		return
	}
	n := ns[current]
	reviewed := inboxNote(n)
	body, e := setCaptureReviewed(root, n, reviewed)
	if e != nil {
		fail(e)
		return
	}
	if e = reload(); e != nil {
		fail(e)
		return
	}
	exitPreview()
	savedText = norm(body)
	setEditor(savedText)
	if reviewed {
		stat("Capture reviewed — the note remains in your vault")
	} else {
		stat("Capture returned to your inbox")
	}
	invalidateDashboard()
}
