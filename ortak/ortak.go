// Paket ortak: iki uçta kullanılan veri modeli ve üretici.
package ortak

import (
	"fmt"
	"math/rand"

	"deney/pb"
)

type Kalem struct {
	Sku    string  `json:"sku"`
	Ad     string  `json:"ad"`
	Adet   int32   `json:"adet"`
	Fiyat  float64 `json:"fiyat"`
	Stokta bool    `json:"stokta"`
}
type Siparis struct {
	Id       int64   `json:"id"`
	Musteri  string  `json:"musteri"`
	Zaman    int64   `json:"zaman"`
	Durum    string  `json:"durum"`
	Kalemler []Kalem `json:"kalemler"`
}

// Uret sabit tohumla ayni icerigi hem JSON yapisi hem protobuf mesaji olarak uretir.
func Uret(n int) (*Siparis, *pb.Siparis) {
	r := rand.New(rand.NewSource(525))
	j := &Siparis{Id: 1000000 + int64(n), Musteri: "musteri-004217", Zaman: 1797840000000, Durum: "HAZIRLANIYOR"}
	p := &pb.Siparis{Id: j.Id, Musteri: j.Musteri, Zaman: j.Zaman, Durum: j.Durum}
	for i := 0; i < n; i++ {
		k := Kalem{fmt.Sprintf("SKU-%08d", r.Intn(1e8)), fmt.Sprintf("urun-%06d", r.Intn(1e6)),
			int32(1 + r.Intn(500)), float64(r.Intn(1000000)) / 100, r.Intn(2) == 1}
		j.Kalemler = append(j.Kalemler, k)
		p.Kalemler = append(p.Kalemler, &pb.Kalem{Sku: k.Sku, Ad: k.Ad, Adet: k.Adet, Fiyat: k.Fiyat, Stokta: k.Stokta})
	}
	return j, p
}
