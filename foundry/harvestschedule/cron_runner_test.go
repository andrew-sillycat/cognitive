package harvestschedule

import "testing"

func TestNormalizeQuartzCron(t *testing.T) {
	tests := map[string]string{
		"0 0 2 * * ?": "0 0 2 * * *",
		"0 2 * * *":   "0 0 2 * * *",
	}
	for input, want := range tests {
		got, err := normalizeQuartzCron(input)
		if err != nil {
			t.Fatalf("normalize %q: %v", input, err)
		}
		if got != want {
			t.Errorf("normalize %q = %q, want %q", input, got, want)
		}
	}
	if _, err := normalizeQuartzCron("0 1 2"); err == nil {
		t.Fatal("short cron should fail")
	}
}
