package schema

import "testing"

func TestLogicIntentRevisionGoldenVectors(t *testing.T) {
	tests := []struct {
		intent string
		want   string
	}{
		{"", "intent@missing"},
		{"   ", "intent@missing"},
		{"ASCII intent", "intent@9dd23836"},
		{"中文目标", "intent@fbdb845a"},
		{"line1\nline2", "intent@42270570"},
		{"😀", "intent@0650a71f"},
	}
	for _, test := range tests {
		if got := LogicIntentRevision(test.intent); got != test.want {
			t.Errorf("LogicIntentRevision(%q) = %q, want %q", test.intent, got, test.want)
		}
	}
}
