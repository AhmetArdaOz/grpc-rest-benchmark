# Bildirideki sekilleri sonuclar/ozet.csv dosyasindan uretir: python grafik.py
import csv, os
import matplotlib; matplotlib.use("Agg")
import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch
B = os.path.dirname(os.path.abspath(__file__))
D = {(int(r["kalem"]), int(r["eszaman"]), r["protokol"]): {k: float(v) for k, v in r.items() if k != "protokol"}
     for r in csv.DictReader(open(B + "/sonuclar/ozet.csv", encoding="utf8"))}
P = ["h1-json", "h2-json", "h1-pb", "grpc"]
AD = ["REST (HTTP/1.1+JSON)", "HTTP/2+JSON", "HTTP/1.1+Protobuf", "gRPC"]
R = ["#2a78d6", "#1baf7a", "#eda100", "#4a3aa7"]
Y = {1: "Küçük yük (1 kalem)", 20: "Orta yük (20 kalem)", 500: "Büyük yük (500 kalem)"}
INK, MUT = "#0b0b0b", "#52514e"
plt.rcParams.update({"font.family": "Times New Roman", "font.size": 8, "axes.edgecolor": "#c3c2b7", "axes.linewidth": .6,
    "xtick.color": MUT, "ytick.color": MUT, "axes.labelcolor": MUT, "text.color": INK, "axes.spines.top": False, "axes.spines.right": False,
    "xtick.major.size": 0, "ytick.major.size": 0})
tr = lambda v, n=1: f"{v:.{n}f}".replace(".", ",")
def kaydet(f, ad): f.savefig(f"{B}/sekiller/{ad}.png", dpi=400); plt.close(f)

# Sekil 1: duzenek
f, a = plt.subplots(figsize=(3.45, 2.2)); a.set_xlim(0, 100); a.set_ylim(0, 64); a.axis("off"); f.subplots_adjust(0, 0, 1, 1)
def kutu(x, y, w, h, t, fc="white", ec=MUT, **k):
    a.add_patch(FancyBboxPatch((x, y), w, h, boxstyle="round,pad=0,rounding_size=1.2", fc=fc, ec=ec, lw=.7))
    if t: a.text(x + w/2, y + h/2, t, ha="center", va="center", **{"fontsize": 6.8, **k})
kutu(1, 9, 30, 53, "", "#f6f6f4"); kutu(69, 9, 30, 53, "", "#f6f6f4")
a.text(16, 57.5, "İstemci konteyneri", ha="center", fontsize=7.5, weight="bold"); a.text(84, 57.5, "Sunucu konteyneri", ha="center", fontsize=7.5, weight="bold")
a.text(16, 53, "8 mantıksal çekirdek", ha="center", fontsize=6.5, color=MUT); a.text(84, 53, "4 mantıksal çekirdek", ha="center", fontsize=6.5, color=MUT)
kutu(4, 35, 24, 14, "Kapalı döngü\nyük üretici\n(1, 16, 128 işçi)"); kutu(4, 13, 24, 17, "Gecikme kaydı\nve veri çözümleme")
kutu(72, 38, 24, 11, "HTTP sunucusu\n(8080)"); kutu(72, 25, 24, 10, "gRPC sunucusu\n(9090)"); kutu(72, 12, 24, 10, "Sayaç ucu\n(7070)")
for y, i in [(47, 0), (41, 1), (35, 2), (29, 3)]:
    a.annotate("", (69, y), (31, y), arrowprops=dict(arrowstyle="<->", color=R[i], lw=1.3, shrinkA=1, shrinkB=1))
    a.text(50, y + .9, AD[i], ha="center", va="bottom", fontsize=6.3)
a.annotate("", (69, 17), (31, 17), arrowprops=dict(arrowstyle="<->", color=MUT, lw=.8, ls=(0, (3, 2)), shrinkA=1, shrinkB=1))
a.text(50, 18, "CPU, bayt, paket, yazma", ha="center", va="bottom", fontsize=6.3, color=MUT)
a.text(50, 3, "Docker köprü ağı, Linux 6.18 (WSL2), AMD Ryzen 7 7800X3D", ha="center", fontsize=6.8, color=MUT)
kaydet(f, "sekil1")

def lejant(f, y): f.legend([plt.Rectangle((0, 0), 1, 1, fc=c) for c in R], AD, loc="upper center", ncol=2, frameon=False, fontsize=7.2,
                           handlelength=.9, handleheight=.9, columnspacing=1.6, bbox_to_anchor=(.5, y))
# Sekil 2: verim
f, ax = plt.subplots(3, 1, figsize=(3.45, 4.5)); f.subplots_adjust(left=.11, right=.99, top=.885, bottom=.075, hspace=.42)
for a, n in zip(ax, Y):
    m = max(D[n, e, p]["rps"] for e in (1, 16, 128) for p in P) / 1e3
    for g, e in enumerate((1, 16, 128)):
        for i, p in enumerate(P):
            d = D[n, e, p]; v = d["rps"] / 1e3; x = g + (i - 1.5) * .21
            a.bar(x, v, .19, color=R[i], zorder=2)
            a.errorbar(x, v, [[v - d["rps_min"]/1e3], [d["rps_max"]/1e3 - v]], color=INK, lw=.6, capsize=1.3, capthick=.6, zorder=3)
            a.text(x, d["rps_max"]/1e3 + m*.025, tr(v, 0 if v >= 100 else 1), ha="center", va="bottom", fontsize=6)
    a.set_xticks(range(3), ["1", "16", "128"]); a.set_ylim(0, m * 1.18); a.grid(axis="y", color="#e1e0d9", lw=.5, zorder=0); a.set_axisbelow(True)
    a.set_title(Y[n], fontsize=8, loc="left", pad=3, weight="bold")
ax[1].set_ylabel("Verim (bin istek/sn)"); ax[2].set_xlabel("Eşzamanlı istek sayısı", labelpad=2); lejant(f, 1.0); kaydet(f, "sekil2")

# Sekil 3: p50-p99, E=128
f, ax = plt.subplots(3, 1, figsize=(3.45, 2.75)); f.subplots_adjust(left=.335, right=.95, top=.93, bottom=.125, hspace=.6)
for a, n in zip(ax, Y):
    m = max(D[n, 128, p]["p99_us"] for p in P) / 1e3
    for i, p in enumerate(P):
        d = D[n, 128, p]; u, w = d["p50_us"]/1e3, d["p99_us"]/1e3; y = 3 - i
        a.plot([u, w], [y, y], color=R[i], lw=1.6, solid_capstyle="round", zorder=2)
        a.plot(u, y, "o", ms=4.6, mfc="white", mec=R[i], mew=1.2, zorder=3); a.plot(w, y, "o", ms=4.8, color=R[i], zorder=3)
        a.text(w + m*.03, y, tr(w), va="center", fontsize=6.5)
    a.set_yticks([3, 2, 1, 0], AD, fontsize=6.6); a.set_ylim(-.6, 3.6); a.set_xlim(0, m*1.13); a.grid(axis="x", color="#e1e0d9", lw=.5)
    a.set_title(Y[n], fontsize=7.6, loc="left", pad=2, weight="bold"); a.tick_params(axis="x", labelsize=6.8, pad=1.5)
ax[2].set_xlabel("Gecikme (ms); içi boş nokta p50, dolu nokta p99", labelpad=2); kaydet(f, "sekil3")

# Sekil 4: CPU kazancinin kaynagi, E=128 (REST = 100)
f, a = plt.subplots(figsize=(3.45, 1.75)); f.subplots_adjust(left=.19, right=.96, top=.83, bottom=.2)
for y, n in zip((2, 1, 0), Y):
    r, h, g = (D[n, 128, p]["sunucu_cpu_us"] for p in ("h1-json", "h1-pb", "grpc")); x = 0
    for v, c, tc in ((g/r, "#d8d7d0", INK), ((h-g)/r, "#4a3aa7", "white"), ((r-h)/r, "#eda100", INK)):
        a.barh(y, v*100 - .6, .52, left=x + .3, color=c); a.text(x + v*50, y, f"%{v*100:.0f}", ha="center", va="center", fontsize=7, color=tc); x += v*100
a.set_yticks([2, 1, 0], ["Küçük yük", "Orta yük", "Büyük yük"]); a.set_xlim(0, 100); a.spines["left"].set_visible(False)
a.set_xlabel("REST'in istek başına sunucu CPU süresi = 100", labelpad=2)
f.legend([plt.Rectangle((0, 0), 1, 1, fc=c) for c in ("#d8d7d0", "#4a3aa7", "#eda100")], ["gRPC'de kalan", "Taşıma kazancı", "Biçim kazancı"], loc="upper center", ncol=3,
         frameon=False, fontsize=7.2, handlelength=.9, handleheight=.9, columnspacing=1.4); kaydet(f, "sekil4")
