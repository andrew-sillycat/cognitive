package schema

import "testing"

func TestValidateBusinessStates(t *testing.T) {
	gov := &GovernanceDef{
		BusinessState: BusinessStateGovernance{MaxValues: 7, RecommendedMin: 3, RecommendedMax: 5},
	}

	tests := []struct {
		name    string
		entity  string
		states  EntityStatesDef
		wantErr bool
	}{
		{"empty states ok", "Task", EntityStatesDef{}, false},
		{"normal 5 ok", "Task", EntityStatesDef{Values: []string{"a", "b", "c", "d", "e"}, Default: "a"}, false},
		{"max 7 ok", "Task", EntityStatesDef{Values: []string{"a", "b", "c", "d", "e", "f", "g"}, Default: "a"}, false},
		{"over 7 fail", "Task", EntityStatesDef{Values: []string{"a", "b", "c", "d", "e", "f", "g", "h"}, Default: "a"}, true},
		{"default not in values", "Task", EntityStatesDef{Values: []string{"a", "b"}, Default: "x"}, true},
		{"duplicate values", "Task", EntityStatesDef{Values: []string{"a", "b", "a"}, Default: "a"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateBusinessStates(tt.entity, tt.states, gov)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateBusinessStates() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateBusinessStates_DefaultGovernance(t *testing.T) {
	// nil governance uses default (max 7)
	states := EntityStatesDef{Values: []string{"a", "b", "c", "d", "e", "f", "g", "h"}, Default: "a"}
	err := ValidateBusinessStates("Task", states, nil)
	if err == nil {
		t.Error("expected error for 8 values with default governance (max 7)")
	}
}

func TestValidateBusinessStateMutation(t *testing.T) {
	tests := []struct {
		name      string
		lifecycle string
		oldVals   []string
		newVals   []string
		wantErr   bool
	}{
		// experimental: 自由改
		{"experimental add", "experimental", []string{"a", "b"}, []string{"a", "b", "c"}, false},
		{"experimental remove", "experimental", []string{"a", "b"}, []string{"a"}, false},
		{"experimental reorder", "experimental", []string{"a", "b"}, []string{"b", "a"}, false},

		// active: 只能加，不能删
		{"active add ok", "active", []string{"a", "b"}, []string{"a", "b", "c"}, false},
		{"active remove fail", "active", []string{"a", "b"}, []string{"a"}, true},
		{"active unchanged ok", "active", []string{"a", "b"}, []string{"a", "b"}, false},

		// deprecated: 冻结
		{"deprecated unchanged ok", "deprecated", []string{"a", "b"}, []string{"a", "b"}, false},
		{"deprecated add fail", "deprecated", []string{"a", "b"}, []string{"a", "b", "c"}, true},
		{"deprecated remove fail", "deprecated", []string{"a", "b"}, []string{"a"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateBusinessStateMutation("Task", tt.lifecycle, tt.oldVals, tt.newVals)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateBusinessStateMutation() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
