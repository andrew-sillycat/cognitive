package mysql

import (
	"database/sql"
	"testing"
)

// TestRelationConfidence 校验可空 confidence 归一：NULL→1.0，有值→原值。
// 修复 graph sync 报 "converting NULL to float64 unsupported"（entity_relation.confidence 历史 NULL 行）。
func TestRelationConfidence(t *testing.T) {
	cases := []struct {
		name string
		in   sql.NullFloat64
		want float64
	}{
		{"null 归一为 1.0", sql.NullFloat64{Valid: false}, 1.0},
		{"有效值保留", sql.NullFloat64{Float64: 0.83, Valid: true}, 0.83},
		{"零值有效保留", sql.NullFloat64{Float64: 0, Valid: true}, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := relationConfidence(c.in); got != c.want {
				t.Errorf("relationConfidence(%+v) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}
