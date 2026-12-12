package schema

import "testing"

func TestNormalizeLifecycleState(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"显式 active", "active", "active"},
		{"显式 deprecated", "deprecated", "deprecated"},
		{"显式 experimental", "experimental", "experimental"},
		{"空 → experimental", "", "experimental"},
		{"非法值 → experimental", "garbage", "experimental"},
		{"大小写不匹配 → experimental", "Active", "experimental"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			et := EntityTypeDef{LifecycleState: c.in}
			et.NormalizeLifecycleState()
			if et.LifecycleState != c.want {
				t.Errorf("LifecycleState = %q, want %q", et.LifecycleState, c.want)
			}
		})
	}
}
