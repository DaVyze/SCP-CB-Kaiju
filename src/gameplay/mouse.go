package gameplay

import "kaijuengine.com/platform/windowing"

// captureMouse hands the mouse to the player's view. The cursor must be hidden
// as well: XWayland only keeps a locked pointer in place while it is
// invisible, otherwise every movement is counted again and the view spins.
func captureMouse(w *windowing.Window) {
	w.LockCursorCenter()
	w.HideCursor()
	w.Mouse.ClearMotion()
}

// releaseMouse gives the cursor back for menus.
func releaseMouse(w *windowing.Window) {
	w.UnlockCursor()
	w.ShowCursor()
	w.Mouse.ClearMotion()
}
