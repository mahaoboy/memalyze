package search

import "testing"

const benchText = "memalyze 在写入前脱敏，每次读取都会记录审计日志；检索先走本地向量，再退回 CJK bigram 关键词。"

func BenchmarkBigramText(b *testing.B) {
	b.SetBytes(int64(len(benchText)))
	b.ReportAllocs()
	for b.Loop() {
		BigramText(benchText)
	}
}

func BenchmarkMatchExpr(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		MatchExpr("审计日志 向量检索")
	}
}
