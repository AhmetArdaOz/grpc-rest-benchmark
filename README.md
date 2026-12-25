# REST ve gRPC Başarım Karşılaştırması

"Bulut İçi Mikroservis İletişiminde RESTful HTTP/JSON ile gRPC Protokollerinin Başarım Karşılaştırması" bildirisinin deney kodu, yapılandırma dosyaları ve ham ölçüm verileri.

Dört yapı karşılaştırılır:

| Koddaki ad | Taşıma | Veri biçimi |
|---|---|---|
| `h1-json` (REST) | HTTP/1.1 | JSON |
| `h2-json` | HTTP/2 | JSON |
| `h1-pb` | HTTP/1.1 | Protobuf |
| `grpc` | HTTP/2 | Protobuf |

`grpc4`, isteklerin dört gRPC bağlantısına dağıtıldığı ek deneydir.

## Dosyalar

- `cmd/sunucu`, `cmd/istemci`: sunucu ve kapalı döngülü yük üretici
- `ortak`: veri üretici ve serileştirme ölçümü
- `siparis.proto`: gRPC servis ve mesaj tanımı
- `pb`: imaj derlenirken üretilen Go kodunun klasörü
- `Dockerfile`, `compose.yaml`: imaj, çekirdek ataması ve çalıştırma ayarları
- `ozet.js`, `grafik.py`: medyan özeti ve şekiller
- `sonuclar`: ham veriler (`olcum.csv`, `ek_baglanti.csv`, `serilestirme.txt`), özet ve koşu kayıtları

## Çalıştırma

Docker ve en az 12 mantıksal çekirdek gerekir. Komutlar `sonuclar` klasöründeki dosyaların üzerine yazar.

Ana deney:

```
docker compose up --build --abort-on-container-exit
```

Ek bağlantı deneyi (Linux/WSL kabuğu):

```
ISTEK=100000 PROTOKOL=grpc,grpc4 CIKTI=ek_baglanti.csv docker compose up --abort-on-container-exit
```

Özet ve şekiller:

```
node ozet.js
python grafik.py
```

Dockerfile araçların ve kütüphanelerin güncel sürümünü kurar. Bildirideki ölçümler Go 1.27.5, grpc-go 1.86.0 ve protobuf-go 1.36.12 ile yapılmıştır.
