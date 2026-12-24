package graphreasoning

import (
	"strconv"
	"testing"
)

func BenchmarkProjectionFanout(b *testing.B) {
	for _, n := range []int{64, 256, 512, 2048, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var g graph
			for i := 0; i < n; i++ {
				id := strconv.Itoa(i)
				g.edges = append(g.edges, Edge{ID: id, From: "center", To: id})
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := g.projectTopology(b.Context()); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
