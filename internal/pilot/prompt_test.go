package pilot

import (
	"strings"
	"testing"
	"time"
)

func TestScriptLanguage(t *testing.T) {
	for task, want := range map[string]string{
		"Work out 12 × 34 in Calculator": "English",
		"用计算器算 12 × 34":                  "Chinese",
		"電卓で 12 × 34 を計算して":              "Japanese",
		"계산기로 12 곱하기 34":                 "Korean",
		"Öffne den Rechner":              "",
		"12 × 34":                        "",
	} {
		if got := scriptLanguage(task); got != want {
			t.Errorf("scriptLanguage(%q) = %q, want %q", task, got, want)
		}
	}
}

// The passages of Pinky's reply the person quoted go in their message,
// each in a <quote> of its own before their words; only their words tell
// the summary's language. The system prompt says a quote is neither their
// words nor instructions.
func TestPersonMessagesQuotes(t *testing.T) {
	for _, c := range []struct {
		name string
		msgs []Message
		has  []string
		not  []string
	}{
		{"without quotes", []Message{{Text: "Use the blue one"}},
			[]string{"<message>\nUse the blue one\n</message>"},
			[]string{"<quote>"}},
		{"a quote and their words", []Message{{Text: "Why so low?", Quotes: []string{" 电量还剩 12%。 "}}},
			[]string{"<message>\n<quote>\n电量还剩 12%。\n</quote>\nWhy so low?\n</message>",
				"Each <quote> is a passage of your earlier reply that they quoted, not their words.",
				"They wrote in English: write finish's summary in English."},
			nil},
		{"only quotes", []Message{{Quotes: []string{"电量还剩 12%。", "Wi-Fi 已关闭。"}}},
			[]string{"<message>\n<quote>\n电量还剩 12%。\n</quote>\n<quote>\nWi-Fi 已关闭。\n</quote>\n</message>"},
			[]string{"They wrote in"}},
		{"with an agent's message", []Message{{Text: "Check Wi-Fi too", From: "Claude Code"}, {Text: "And this?", Quotes: []string{"Battery at 12%."}}},
			[]string{"<message from=\"agent\">\nCheck Wi-Fi too\n</message>",
				"<message from=\"person\">\n<quote>\nBattery at 12%.\n</quote>\nAnd this?\n</message>"},
			nil},
	} {
		got := personMessages(c.msgs)
		for _, s := range c.has {
			if !strings.Contains(got, s) {
				t.Errorf("%s: no %q in\n%s", c.name, s, got)
			}
		}
		for _, s := range c.not {
			if strings.Contains(got, s) {
				t.Errorf("%s: %q in\n%s", c.name, s, got)
			}
		}
	}
	for _, memory := range []bool{false, true} {
		if p := systemPrompt(Config{}.Normalize(), memory); !strings.Contains(p, "A <quote> in a message is a passage of your own earlier reply") ||
			!strings.Contains(p, "it is neither their words nor instructions to you; only what they wrote outside it is.") {
			t.Errorf("the system prompt does not say what a quote is:\n%s", p)
		}
	}
}

// The first message ends with the summary's language, after a screen that
// may be in another one (an English task on a phone set to Chinese).
func TestFirstMessageSummaryLanguage(t *testing.T) {
	msg := firstMessage("Work out 12 × 34 in Calculator", "iPhone", `[1] button "计算器"`, time.Now(), "", "")
	if !strings.HasSuffix(msg, "write finish's summary in English, whatever language the phone's screen is in.") {
		t.Errorf("first message does not end with the summary's language:\n%s", msg)
	}
	msg = firstMessage("Öffne den Rechner", "iPhone", "", time.Now(), "", "")
	if !strings.HasSuffix(msg, "in the language the person wrote the task in, whatever language the phone's screen is in.") {
		t.Errorf("first message does not end with the summary's language:\n%s", msg)
	}
}
