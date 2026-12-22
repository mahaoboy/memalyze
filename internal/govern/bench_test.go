package govern

import (
	"strings"
	"testing"
)

// benchMemory 模拟一条带多种敏感信息的典型 agent 记忆（约 300 字节）。
const benchMemory = "客户张三反馈订单问题，手机 13800138000，邮箱 zhangsan@example.com，" +
	"身份证 110101199003071234，退款到卡号 6222021234567890123。" +
	"调试时临时 key 为 sk-abcdefghijklmnopqrstuvwxyz123456，处理完成后请删除。"

// benchClean 不含任何敏感信息，衡量"无命中"时的规则扫描开销。
const benchClean = "本周迭代计划：完成检索降级路径的超时控制，补充审计导出的 CSV 字段说明，" +
	"并整理 v0.3 的发布清单与回归用例。"

func BenchmarkRedactSensitive(b *testing.B) {
	r, err := Default()
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchMemory)))
	b.ReportAllocs()
	for b.Loop() {
		r.Redact(benchMemory)
	}
}

func BenchmarkRedactClean(b *testing.B) {
	r, err := Default()
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(benchClean)))
	b.ReportAllocs()
	for b.Loop() {
		r.Redact(benchClean)
	}
}

func BenchmarkRedactLarge4KB(b *testing.B) {
	r, err := Default()
	if err != nil {
		b.Fatal(err)
	}
	doc := strings.Repeat(benchClean, 12) + benchMemory
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	for b.Loop() {
		r.Redact(doc)
	}
}
