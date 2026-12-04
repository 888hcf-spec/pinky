package ios

import "testing"

// wdaMenuTree is Preview's New Document menu, cut down from what
// WebDriverAgent 16.15.3 sent on the iPhone 17e Simulator (iOS 27.0,
// 390×844 points at 3x, 2026-12-04), without the attributes Pinky does not
// read: each item is a Cell with no label, which WDA calls accessible and
// XCTest does not, holding the item's Button of the same frame.
const wdaMenuTree = `{
 "type": "Application", "label": "Preview", "name": "Preview", "isEnabled": "1", "isVisible": "1", "isAccessible": "0", "isNativeAccessibilityElement": "0", "rect": {"x": 0, "y": 0, "width": 390, "height": 844},
 "children": [
  {"type": "Window", "isEnabled": "1", "isVisible": "1", "isAccessible": "0", "isNativeAccessibilityElement": "0", "rect": {"x": 0, "y": 0, "width": 390, "height": 844}, "children": [
   {"type": "Other", "isEnabled": "1", "isVisible": "1", "isAccessible": "0", "isNativeAccessibilityElement": "0", "rect": {"x": 70, "y": 228, "width": 250, "height": 105}, "children": [
    {"type": "CollectionView", "isEnabled": "1", "isVisible": "1", "isAccessible": "0", "isNativeAccessibilityElement": "0", "rect": {"x": 70, "y": 228, "width": 250, "height": 845}, "children": [
     {"type": "Cell", "isEnabled": "1", "isVisible": "1", "isAccessible": "1", "isNativeAccessibilityElement": "0", "rect": {"x": 70, "y": 238, "width": 250, "height": 43}, "children": [
      {"type": "Button", "label": "New Empty Image", "name": "New Empty Image", "traits": "Button", "isEnabled": "1", "isVisible": "1", "isAccessible": "1", "isNativeAccessibilityElement": "1", "rect": {"x": 70, "y": 238, "width": 250, "height": 43}, "children": [
       {"type": "Image", "label": "compose", "name": "square.and.pencil", "rawIdentifier": "square.and.pencil", "traits": "Image", "isEnabled": "1", "isVisible": "1", "isAccessible": "0", "isNativeAccessibilityElement": "0", "rect": {"x": 99, "y": 248, "width": 22, "height": 21}}
      ]}
     ]},
     {"type": "Cell", "isEnabled": "1", "isVisible": "1", "isAccessible": "1", "isNativeAccessibilityElement": "0", "rect": {"x": 70, "y": 280, "width": 250, "height": 43}, "children": [
      {"type": "Button", "label": "New from Clipboard", "name": "New from Clipboard", "traits": "NotEnabled, Button", "isEnabled": "0", "isVisible": "1", "isAccessible": "1", "isNativeAccessibilityElement": "1", "rect": {"x": 70, "y": 280, "width": 250, "height": 43}, "children": [
       {"type": "Image", "label": "Document on a clipboard", "name": "document.on.clipboard", "rawIdentifier": "document.on.clipboard", "traits": "Image", "isEnabled": "1", "isVisible": "1", "isAccessible": "0", "isNativeAccessibilityElement": "0", "rect": {"x": 99, "y": 289, "width": 22, "height": 25}}
      ]}
     ]}
    ]}
   ]}
  ]}
 ]
}`

// On the Simulator, a read of Preview's New Document menu listed each item
// twice: the item's button, and a button "" of its cell at the same place.
// Each item is listed once, as its button (wdaAccessible).
func TestWDAMenuItemsOnce(t *testing.T) {
	read := func(root *wdaNode) string {
		t.Helper()
		els, _, _ := wdaScreenElements(root, 3, 1170, 2532, wdaTreeApp(root))
		return listing(els)
	}
	const want = `button "New Empty Image" {210 714 750 129}
button "New from Clipboard" {210 840 750 129}`
	if got := read(parseWDATree(t, wdaMenuTree)); got != want {
		t.Errorf("menu:\n%s\nwant:\n%s", got, want)
	}

	// A cell whose first child carries no label still stands for its item.
	root := parseWDATree(t, wdaMenuTree)
	cell := &root.Children[0].Children[0].Children[0].Children[0]
	cell.Children[0] = wdaNode{Type: "Other", Rect: cell.Rect, Visible: true, Accessible: true}
	const unnamed = `button "" {210 714 750 129}
button "New from Clipboard" {210 840 750 129}`
	if got := read(root); got != unnamed {
		t.Errorf("item without a label:\n%s\nwant:\n%s", got, unnamed)
	}
}
