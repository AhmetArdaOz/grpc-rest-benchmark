// Istemci: kapali dongu yuk uretici. Her kosul icin gecikme, verim, CPU ve ag baytini CSV olarak yazar.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"deney/ortak"
	"deney/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

type olcum struct{ Cpu, Rx, Tx, Paket, Yazma int64 }

func sunucu() (o olcum) {
	r, err := http.Get("http://sunucu:7070/")
	if err != nil {
		log.Fatal(err)
	}
	defer r.Body.Close()
	json.NewDecoder(r.Body).Decode(&o)
	return
}
func benimCPU() int64 {
	var u syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return u.Utime.Sec*1e6 + u.Utime.Usec + u.Stime.Sec*1e6 + u.Stime.Usec
}

func hazirla(p string, n, es int) (func() error, func()) {
	if p == "grpc4" { // ek deney: istekler 4 ayri gRPC baglantisina sirayla dagitilir
		var fs []func() error
		var ks []func()
		for i := 0; i < 4; i++ {
			f, k := hazirla("grpc", n, es)
			fs, ks = append(fs, f), append(ks, k)
		}
		var i atomic.Uint64
		return func() error { return fs[i.Add(1)%4]() }, func() {
			for _, k := range ks {
				k()
			}
		}
	}
	if p == "grpc" {
		c, err := grpc.NewClient("sunucu:9090", grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Fatal(err)
		}
		s := pb.NewSiparisServisiClient(c)
		return func() error {
			x, err := s.Getir(context.Background(), &pb.Istek{KalemSayisi: int32(n)})
			if err == nil && len(x.Kalemler) != n {
				err = fmt.Errorf("eksik veri")
			}
			return err
		}, func() { c.Close() }
	}
	pr := new(http.Protocols)
	if p == "h2-json" {
		pr.SetUnencryptedHTTP2(true)
	} else {
		pr.SetHTTP1(true)
	}
	t := &http.Transport{Protocols: pr, MaxIdleConns: es, MaxIdleConnsPerHost: es, MaxConnsPerHost: es, DisableCompression: true}
	c := &http.Client{Transport: t}
	yol := "json"
	if p == "h1-pb" {
		yol = "pb"
	}
	url := fmt.Sprintf("http://sunucu:8080/%s/%d", yol, n)
	return func() error {
		r, err := c.Get(url)
		if err != nil {
			return err
		}
		b, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil {
			return err
		}
		k := 0
		if yol == "pb" {
			var x pb.Siparis
			err = proto.Unmarshal(b, &x)
			k = len(x.Kalemler)
		} else {
			var x ortak.Siparis
			err = json.Unmarshal(b, &x)
			k = len(x.Kalemler)
		}
		if err == nil && k != n {
			err = fmt.Errorf("eksik veri")
		}
		return err
	}, t.CloseIdleConnections
}

func kos(f func() error, es, top int, lat []int64) (time.Duration, int64) {
	var sira, hata atomic.Int64
	var wg sync.WaitGroup
	t0 := time.Now()
	for w := 0; w < es; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := sira.Add(1) - 1
				if i >= int64(top) {
					return
				}
				a := time.Now()
				if f() != nil {
					hata.Add(1)
				}
				if lat != nil {
					lat[i] = time.Since(a).Nanoseconds()
				}
			}
		}()
	}
	wg.Wait()
	return time.Since(t0), hata.Load()
}

func main() {
	temel := flag.Int("istek", 100000, "kosul basina istek; eszaman=1 icin 1/10, 500 kalem icin 1/5")
	tekrar := flag.Int("tekrar", 5, "tekrar")
	cikti := flag.String("cikti", "/sonuclar/olcum.csv", "")
	prot := flag.String("protokol", "h1-json,h2-json,h1-pb,grpc", "")
	flag.Parse()
	for i := 0; ; i++ {
		if r, err := http.Get("http://sunucu:7070/"); err == nil {
			r.Body.Close()
			break
		} else if i > 50 {
			log.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
	}
	d, err := os.Create(*cikti)
	if err != nil {
		log.Fatal(err)
	}
	defer d.Close()
	fmt.Fprintln(d, "tekrar,protokol,kalem,eszaman,istek,hata,sure_s,rps,ort_us,p50_us,p95_us,p99_us,sunucu_cpu_us,istemci_cpu_us,ag_bayt,paket,yazma")
	type kosul struct {
		p     string
		n, es int
	}
	var ks []kosul
	for _, p := range strings.Split(*prot, ",") {
		for _, n := range []int{1, 20, 500} {
			for _, es := range []int{1, 16, 128} {
				ks = append(ks, kosul{p, n, es})
			}
		}
	}
	rg := rand.New(rand.NewSource(525))
	for t := 1; t <= *tekrar; t++ {
		rg.Shuffle(len(ks), func(a, b int) { ks[a], ks[b] = ks[b], ks[a] }) // siralama etkisini azalt
		for _, k := range ks {
			istek := *temel
			if k.es == 1 {
				istek = *temel / 10
			} else if k.n == 500 {
				istek = *temel / 5
			}
			f, kapat := hazirla(k.p, k.n, k.es)
			kos(f, k.es, istek/10, nil) // isinma
			lat := make([]int64, istek)
			s0, c0 := sunucu(), benimCPU()
			sure, hata := kos(f, k.es, istek, lat)
			c1, s1 := benimCPU(), sunucu()
			kapat()
			sort.Slice(lat, func(a, b int) bool { return lat[a] < lat[b] })
			var top int64
			for _, x := range lat {
				top += x
			}
			q := func(p float64) float64 { return float64(lat[int(p*float64(len(lat)-1))]) / 1e3 }
			N := float64(istek)
			fmt.Fprintf(d, "%d,%s,%d,%d,%d,%d,%.4f,%.1f,%.2f,%.2f,%.2f,%.2f,%.3f,%.3f,%.1f,%.3f,%.3f\n", t, k.p, k.n, k.es, istek, hata,
				sure.Seconds(), N/sure.Seconds(), float64(top)/N/1e3, q(.5), q(.95), q(.99),
				float64(s1.Cpu-s0.Cpu)/N, float64(c1-c0)/N, float64(s1.Rx+s1.Tx-s0.Rx-s0.Tx)/N, float64(s1.Paket-s0.Paket)/N, float64(s1.Yazma-s0.Yazma)/N)
		}
		fmt.Println("tekrar", t, "bitti", time.Now().Format("15:04:05"))
	}
}
