package ortak

import (
	"encoding/json"
	"fmt"
	"testing"

	"deney/pb"
	"google.golang.org/protobuf/proto"
)

func BenchmarkSerilestirme(b *testing.B) {
	for _, n := range []int{1, 20, 500} {
		j, p := Uret(n)
		jb, _ := json.Marshal(j)
		pbb, _ := proto.Marshal(p)
		b.Run(fmt.Sprintf("json-yaz/%d", n), func(b *testing.B) {
			b.ReportMetric(float64(len(jb)), "bayt")
			for i := 0; i < b.N; i++ { json.Marshal(j) }
		})
		b.Run(fmt.Sprintf("json-oku/%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ { var x Siparis; json.Unmarshal(jb, &x) }
		})
		b.Run(fmt.Sprintf("pb-yaz/%d", n), func(b *testing.B) {
			b.ReportMetric(float64(len(pbb)), "bayt")
			for i := 0; i < b.N; i++ { proto.Marshal(p) }
		})
		b.Run(fmt.Sprintf("pb-oku/%d", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ { var x pb.Siparis; proto.Unmarshal(pbb, &x) }
		})
	}
}
