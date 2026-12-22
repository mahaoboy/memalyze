package embed

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// 1024 维与默认模型 qwen3-embedding:0.6b 一致。
const benchDim = 1024

func randVectors(n int) [][]float32 {
	r := rand.New(rand.NewPCG(42, 42))
	out := make([][]float32, n)
	for i := range out {
		v := make([]float32, benchDim)
		for j := range v {
			v[j] = r.Float32()*2 - 1
		}
		out[i] = v
	}
	return out
}

func BenchmarkCosine1024(b *testing.B) {
	vs := randVectors(2)
	b.ReportAllocs()
	for b.Loop() {
		_, _ = Cosine(vs[0], vs[1])
	}
}

func BenchmarkEncodeDecode1024(b *testing.B) {
	v := randVectors(1)[0]
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Decode(Encode(v)); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkTopK 衡量单二进制设计下暴力余弦扫描的真实上限（README 中的 ~10k 条建议即来源于此）。
func BenchmarkTopK(b *testing.B) {
	for _, n := range []int{1_000, 10_000} {
		vectors := randVectors(n)
		query := randVectors(1)[0]
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				TopK(query, vectors, 5)
			}
		})
	}
}
