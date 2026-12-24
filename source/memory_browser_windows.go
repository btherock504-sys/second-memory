package main

const idBrowserMemory = 137
const idStopBrowserMemory = 138

var activeMemoryBrowser *memoryBrowser

func stopBrowserMemory() {
	if activeMemoryBrowser != nil {
		activeMemoryBrowser.close()
		activeMemoryBrowser = nil
	}
}
func openBrowserMemory() {
	if root == "" {
		msg("Open a vault first.", 0x30)
		return
	}
	if activeMemoryBrowser == nil {
		b, e := startMemoryBrowser(root)
		if e != nil {
			fail(e)
			return
		}
		activeMemoryBrowser = b
	}
	if call(shell, "ShellExecuteW", hwnd, ptr(w("open")), ptr(w(activeMemoryBrowser.url)), 0, 0, 1) <= 32 {
		stopBrowserMemory()
		msg("Could not open the default browser.", 0x30)
		return
	}
	stat("Browser Companion open · local vault access only")
}
