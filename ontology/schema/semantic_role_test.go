package schema

import "testing"

func TestNormalizeSemanticRole(t *testing.T) {
	cases := []struct {
		name      string
		in        PropertyDef
		wantRole  string
		wantLex   bool
		wantEmbed bool
	}{
		{"显式 embedding", PropertyDef{SemanticRole: "embedding"}, "embedding", false, true},
		{"显式 lexical", PropertyDef{SemanticRole: "lexical"}, "lexical", true, false},
		{"显式组合", PropertyDef{SemanticRole: "lexical+embedding"}, "lexical+embedding", true, true},
		{"旧 Vectorized 归一", PropertyDef{Vectorized: true}, "embedding", false, true},
		{"旧 Searchable 归一", PropertyDef{Searchable: true}, "lexical", true, false},
		{"旧开关组合", PropertyDef{Searchable: true, Vectorized: true}, "lexical+embedding", true, true},
		{"显式优先于旧开关(声明 lexical + Vectorized)", PropertyDef{SemanticRole: "lexical", Vectorized: true}, "lexical+embedding", true, true},
		{"无声明", PropertyDef{}, "none", false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := c.in
			p.NormalizeSemanticRole()
			if p.SemanticRole != c.wantRole {
				t.Errorf("SemanticRole = %q, want %q", p.SemanticRole, c.wantRole)
			}
			if p.HasLexical() != c.wantLex {
				t.Errorf("HasLexical() = %v, want %v", p.HasLexical(), c.wantLex)
			}
			if p.HasEmbedding() != c.wantEmbed {
				t.Errorf("HasEmbedding() = %v, want %v", p.HasEmbedding(), c.wantEmbed)
			}
			// 归一后旧开关与 role 一致（供既有 projection 消费方）
			if p.Searchable != c.wantLex {
				t.Errorf("回写 Searchable = %v, want %v", p.Searchable, c.wantLex)
			}
			if p.Vectorized != c.wantEmbed {
				t.Errorf("回写 Vectorized = %v, want %v", p.Vectorized, c.wantEmbed)
			}
		})
	}
}
