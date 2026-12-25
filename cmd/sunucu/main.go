// Sunucu: ayni siparis verisini REST (JSON), HTTP+Protobuf ve gRPC ile sunar.
package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"syscall"

	"deney/ortak"
	"deney/pb"

	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

var jveri = map[int]*ortak.Siparis{}
var pveri = map[int]*pb.Siparis{}

type servis struct{ pb.UnimplementedSiparisServisiServer }

func (servis) Getir(_ context.Context, i *pb.Istek) (*pb.Siparis, error) {
	return pveri[int(i.KalemSayisi)], nil
}

func sayac(ad string) int64 {
	b, _ := os.ReadFile("/sys/class/net/eth0/statistics/" + ad)
	v, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	return v
}

// yazmaCagrisi: surecin toplam write/writev sistem cagrisi sayisi (/proc/self/io, syscw)
func yazmaCagrisi() int64 {
	b, _ := os.ReadFile("/proc/self/io")
	for _, s := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(s, "syscw: ") {
			v, _ := strconv.ParseInt(s[7:], 10, 64)
			return v
		}
	}
	return 0
}

func main() {
	for _, n := range []int{1, 20, 500} {
		jveri[n], pveri[n] = ortak.Uret(n)
	}
	yaz := func(w http.ResponseWriter, tur string, b []byte) {
		w.Header().Set("Content-Type", tur)
		w.Header().Set("Content-Length", strconv.Itoa(len(b)))
		w.Write(b)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /json/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.PathValue("n"))
		b, _ := json.Marshal(jveri[n])
		yaz(w, "application/json", b)
	})
	mux.HandleFunc("GET /pb/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.PathValue("n"))
		b, _ := proto.Marshal(pveri[n])
		yaz(w, "application/x-protobuf", b)
	})
	// Olcum ucu ayri portta; CPU suresi (us) ve eth0 bayt sayaclari
	go func() {
		m := http.NewServeMux()
		m.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
			var u syscall.Rusage
			syscall.Getrusage(syscall.RUSAGE_SELF, &u)
			json.NewEncoder(w).Encode(map[string]int64{
				"cpu": u.Utime.Sec*1e6 + u.Utime.Usec + u.Stime.Sec*1e6 + u.Stime.Usec,
				"rx":  sayac("rx_bytes"), "tx": sayac("tx_bytes"),
				"paket": sayac("rx_packets") + sayac("tx_packets"), "yazma": yazmaCagrisi(),
			})
		})
		log.Fatal(http.ListenAndServe(":7070", m))
	}()
	go func() {
		l, err := net.Listen("tcp", ":9090")
		if err != nil {
			log.Fatal(err)
		}
		s := grpc.NewServer()
		pb.RegisterSiparisServisiServer(s, servis{})
		log.Fatal(s.Serve(l))
	}()
	pr := new(http.Protocols)
	pr.SetHTTP1(true)
	pr.SetUnencryptedHTTP2(true)
	log.Fatal((&http.Server{Addr: ":8080", Handler: mux, Protocols: pr}).ListenAndServe())
}
