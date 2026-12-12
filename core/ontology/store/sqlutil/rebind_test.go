package sqlutil

import "testing"

func TestRebindPostgres_LexicalSafety(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "basic_placeholders",
			in:   "SELECT id, name FROM entity WHERE tenant_id = ? AND entity_type = ? LIMIT ?",
			want: "SELECT id, name FROM entity WHERE tenant_id = $1 AND entity_type = $2 LIMIT $3",
		},
		{
			name: "single_quoted_literal_with_escaped_quote",
			in:   "SELECT * FROM t WHERE note = 'what''s up? really?' AND id = ?",
			want: "SELECT * FROM t WHERE note = 'what''s up? really?' AND id = $1",
		},
		{
			name: "double_quoted_identifier",
			in:   `SELECT "col?name", "reads" FROM rule_trace WHERE trace_id = ?`,
			want: `SELECT "col?name", "reads" FROM rule_trace WHERE trace_id = $1`,
		},
		{
			name: "comments_and_dollar_quotes",
			in:   "SELECT $$raw ? body$$, /* block ? */ a FROM t -- line ?\nWHERE b = ?",
			want: "SELECT $$raw ? body$$, /* block ? */ a FROM t -- line ?\nWHERE b = $1",
		},
		{
			name: "escaped_double_question_mark",
			in:   "SELECT data ?? 'key' FROM t WHERE id = ?",
			want: "SELECT data ? 'key' FROM t WHERE id = $1",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RebindPostgres(tc.in); got != tc.want {
				t.Fatalf("RebindPostgres:\n got: %s\nwant: %s", got, tc.want)
			}
		})
	}
}
