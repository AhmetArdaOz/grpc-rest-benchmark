// Ham olcumlerden medyan/aralik ozetleri uretir: node ozet.js
const fs=require('fs');const L=fs.readFileSync(__dirname+'/sonuclar/olcum.csv','utf8').trim().split(/\r?\n/).map(x=>x.split(','));
const H=L.shift(),g={};for(const r of L){const o=Object.fromEntries(H.map((h,i)=>[h,r[i]]));(g[[o.kalem,o.eszaman,o.protokol]]??=[]).push(o)}
const med=a=>{a=[...a].sort((x,y)=>x-y);const m=a.length>>1;return a.length%2?a[m]:(a[m-1]+a[m])/2};
const cols=['rps','ort_us','p50_us','p95_us','p99_us','sunucu_cpu_us','istemci_cpu_us','ag_bayt','paket','yazma'];
const out=[['kalem','eszaman','protokol','n','hata',...cols,'rps_min','rps_max']];
for(const n of [1,20,500])for(const e of [1,16,128])for(const p of ['h1-json','h2-json','h1-pb','grpc']){const a=g[[n,e,p]];if(!a)continue;const r=a.map(x=>+x.rps);
out.push([n,e,p,a.length,a.reduce((s,x)=>s+ +x.hata,0),...cols.map(c=>+med(a.map(x=>+x[c])).toFixed(2)),Math.min(...r),Math.max(...r)])}
fs.writeFileSync(__dirname+'/sonuclar/ozet.csv',out.map(r=>r.join(',')).join('\n'));console.log(out.map(r=>r.join('\t')).join('\n'));
const s={};for(const l of fs.readFileSync(__dirname+'/sonuclar/serilestirme.txt','utf8').split('\n')){const m=l.match(/^BenchmarkSerilestirme\/(\S+?)-\d+\s+\d+\s+([\d.]+) ns\/op(?:\s+([\d.]+) bayt)?.*?([\d.]+) B\/op\s+(\d+) allocs/);if(m)(s[m[1]]??=[]).push([+m[2],+m[3]||0,+m[4],+m[5]])}
for(const[k,v]of Object.entries(s))console.log(k,'ns',med(v.map(x=>x[0])),'bayt',v[0][1],'B/op',med(v.map(x=>x[2])),'alloc',v[0][3],'n',v.length);
