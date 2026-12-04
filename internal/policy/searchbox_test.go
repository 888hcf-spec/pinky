package policy

import (
	"testing"

	"github.com/DIYgod/pinky/internal/screen"
)

// Read-only mode types into an app's own search box that reads as no field,
// only its placeholder (Xianyu, GitHub issue #76), and still into no other
// field.
func TestReadOnlyImpliedSearchBox(t *testing.T) {
	xianyu := screen.App{Name: "闲鱼", ID: "com.taobao.fleamarket"}
	el := func(role, label string, y int) screen.Element {
		return screen.Element{Role: role, Label: label, Bounds: screen.Rect{X: 100, Y: y, W: 600, H: 80}}
	}
	search := func(els ...screen.Element) *screen.Screen {
		return &screen.Screen{App: xianyu, Width: 1170, Height: 2532, Keyboard: true, Elements: append([]screen.Element{
			el(screen.RoleButton, "返回", 150),
			el(screen.RoleText, "搜索宝贝/帖子/用户", 150),
			el(screen.RoleButton, "搜索", 150),
		}, els...)}
	}
	noKeyboard := search()
	noKeyboard.Keyboard = false
	buttonOnly := &screen.Screen{App: xianyu, Width: 1170, Height: 2532, Keyboard: true, Elements: []screen.Element{
		el(screen.RoleButton, "搜索", 150),
		el(screen.RoleText, "你好", 1500),
	}}
	low := &screen.Screen{App: xianyu, Width: 1170, Height: 2532, Keyboard: true, Elements: []screen.Element{
		el(screen.RoleText, "搜索聊天记录", 1500),
	}}
	e := commitsEngine(t)
	for _, tc := range []struct {
		name   string
		target *screen.Element
		s      *screen.Screen
		want   Decision
	}{
		{"placeholder at the top", nil, search(), Allow},
		{"placeholder as the target", &search().Elements[1], search(), Allow},
		{"no keyboard", nil, noKeyboard, Deny},
		{"another field on screen", nil, search(el(screen.RoleInput, "留言", 2000)), Deny},
		{"only a search button", nil, buttonOnly, Deny},
		{"search words low on the screen", nil, low, Deny},
		{"an ordinary field", &screen.Element{Role: screen.RoleInput, Label: "留言", States: []string{screen.StateFocused}}, search(), Deny},
		{"no screen", nil, nil, Deny},
	} {
		in := Input{Op: OpType, App: xianyu, Text: "奥特曼", Target: tc.target, Screen: tc.s, ReadOnly: true}
		v := e.Evaluate(in)
		if v.Decision != tc.want || (tc.want == Deny && v.Rule != RuleReadOnly) {
			t.Errorf("%s: %+v, want %v", tc.name, v, tc.want)
		}
	}
}

// A field is a search box by its name or its resource id, never by the text
// typed into it (GitHub issue #269): a chat's compose field that holds "Did
// you find it?" is none, and a search box that only its hint names stays one
// once it holds text.
func TestSearchFieldByName(t *testing.T) {
	for _, tc := range []struct {
		name string
		el   screen.Element
		want bool
	}{
		{"a search label", screen.Element{Label: "Search"}, true},
		{"a message that names search", screen.Element{Label: "Did you find it?", Content: "Did you find it?", Hint: "Message"}, false},
		{"a message after the field's name", screen.Element{Label: "Message, Did you find it?", Content: "Did you find it?"}, false},
		{"text in a box its hint names", screen.Element{Label: "cats", Content: "cats", Hint: "Search"}, true},
		{"text after the box's name", screen.Element{Label: "搜索, cats", Content: "cats"}, true},
		{"text in a box its id names", screen.Element{Label: "cats", Content: "cats", ID: "com.example.app:id/search_src_text"}, true},
	} {
		el := tc.el
		el.Role = screen.RoleInput
		if got := IsSearchField(&el); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	if IsSearchField(nil) {
		t.Error("no field is a search field")
	}

	// Read-only, the agent types on into a search box that holds text, and
	// not into a chat's composer whose message names search.
	chat := screen.App{Name: "Chatter", ID: "com.example.chatter"}
	focused := []string{screen.StateFocused, screen.StateEditable}
	e := commitsEngine(t)
	for _, tc := range []struct {
		name string
		el   screen.Element
		want Decision
	}{
		{"a search box that holds text", screen.Element{Role: screen.RoleInput, Label: "保温", Content: "保温", Hint: "搜索", States: focused}, Allow},
		{"a composer whose message names search", screen.Element{Role: screen.RoleInput, Label: "帮我搜索一下", Content: "帮我搜索一下", Hint: "发消息", States: focused}, Deny},
	} {
		el := tc.el
		v := e.Evaluate(Input{Op: OpType, App: chat, Text: "杯", Target: &el, ReadOnly: true})
		if v.Decision != tc.want || (tc.want == Deny && v.Rule != RuleReadOnly) {
			t.Errorf("read-only, %s: %+v, want %v", tc.name, v, tc.want)
		}
	}
}
