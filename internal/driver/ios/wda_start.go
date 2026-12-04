package ios

import (
	"context"
	"time"

	"github.com/DIYgod/pinky/internal/screen"
)

// An app that has just come to the front can list nothing yet. On the
// iPhone 17e Simulator (iOS 27.0, WebDriverAgent 16.15.3, 2026-12-04),
// phone_launch of Preview, which was not running: WDA's activate returned
// after 3.3 to 5.3 s with the app's launch screen in front, one flat gray,
// settling took that still picture 0.5 s later, and the read found the
// app's tree with only containers (Application, Window and twelve Others,
// none with a label or an accessibility element): no element, and OCR read
// only the status bar. Trees asked for in the next second came in 60 ms and
// were the same; the next took 2.4 to 2.8 s and held Preview's first
// screen, 13 elements, 3.2 to 3.9 s after the first read (four launches).
// An app started by a tap on its icon, or opened in another language
// (LaunchLocale quits it first), comes up the same way.
//
// So a read whose tree lists nothing, of an app the read before did not
// show (another app, or the same app in another process) and with the
// screen unlocked, asks for the tree again every wdaStartPoll for
// wdaStartWait, and waits for the last one it asked for wdaStartLate more,
// until one lists something; then it reads the screen again, picture and
// all. An app that never lists anything, such as a game, costs one wait
// when it comes to the front, not one each read. The iOS 27 path waits for
// such an app too (raxEmptyWait).

var (
	// wdaStartWait is how long a read asks for the tree of an app that has
	// just come to the front and lists nothing.
	wdaStartWait = 3 * time.Second
	// wdaStartLate is how much longer it waits for the last tree it asked
	// for: an app's tree is slow while it draws its first screen.
	wdaStartLate = 3 * time.Second
	// wdaStartPoll is the pause between two of those trees.
	wdaStartPoll = 250 * time.Millisecond
)

// startingUp reports whether a read shows an app that may still be coming
// up: a whole tree that lists no element, the screen unlocked, and an app
// other than the home screen that the read before did not show in this
// process (before).
func (d *WDADevice) startingUp(s *screen.Screen, before wdaApp) bool {
	if s.Locked || s.TreeTooSlow || s.Partial || s.App.ID == "" || s.App.ID == springBoard {
		return false
	}
	for _, e := range s.Elements {
		if e.Source == screen.SourceTree {
			return false
		}
	}
	now := d.trees.shown()
	return now.BundleID != "" && !sameProcess(now, before)
}

// sameProcess reports whether two of WDA's answers name one app in one
// process; a missing pid matches any.
func sameProcess(a, b wdaApp) bool {
	return a.BundleID == b.BundleID && (a.PID == 0 || b.PID == 0 || a.PID == b.PID)
}

// awaitStart waits for the tree in front to list an element: it asks for
// the tree every wdaStartPoll for wdaStartWait, and waits for the last one
// wdaStartLate more, all within half the time ctx has left, which the read
// after it needs. It reports whether one listed something. A tree it gave
// up on goes on, and the next read takes it unless an input went out since
// (tree).
func (d *WDADevice) awaitStart(ctx context.Context, app string) bool {
	start := time.Now()
	ask, end := start.Add(wdaStartWait), start.Add(wdaStartWait+wdaStartLate)
	if dl, ok := ctx.Deadline(); ok {
		if half := start.Add(dl.Sub(start) / 2); half.Before(end) {
			end = half
		}
	}
	wctx, cancel := context.WithDeadline(ctx, end)
	defer cancel()
	lists := false
	for !lists {
		if sleepCtx(wctx, wdaStartPoll) != nil || time.Now().After(ask) {
			break
		}
		root, err := d.tree(wctx, wdaDepth)
		if err != nil {
			break
		}
		els, _, _ := d.elementsOf(root)
		lists = len(els) > 0
	}
	if d.log != nil {
		d.log.Info("iphone: waited for an app that listed nothing yet", "device", d.info.ID, "app", app,
			"waited", time.Since(start).Round(time.Millisecond), "lists", lists)
	}
	return lists
}
