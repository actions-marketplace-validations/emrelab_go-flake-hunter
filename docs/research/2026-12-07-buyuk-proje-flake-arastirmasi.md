# Büyük projelerde flake sorunu — fırsat araştırması

**Tarih:** 7 Aralık 2026
**Durum:** Araştırma + öneri. Uygulama, commit veya yayın yetkisi vermez.
**Kapsam:** `go-flake-hunter` v0.5.2 (0 yıldız, 22 açık issue + 1 açık PR, 158 commit) için tek soru: *hangi gerçek problemi çözersek proje öne çıkar?*
**Yöntem:** GitHub API sayımları, Kubernetes flake metrikleri, kök-neden literatürü, rakip ürün dokümanları, yerel mekanizma spike'ı. Her yük taşıyan iddia işaretli: **✅ doğrulandı** (sayfayı/API'yi açtım veya kodu çalıştırdım), **🟡 çıkarım** (birkaç kaynaktan türetildi), **🔴 hipotez** (doğrulanmadı, yön).

---

## 1. Sonuç

Ürünün eksiği özellik değil, **kanıt hacmi ve giriş kapısı**. Bugünkü farklılaştırıcı ("flake → minimal witness → kalıcı regresyon testi") doğru; ama (a) bir haftada 1.407 flake olayı üreten Kubernetes gibi bir korpusta görünmüyor, (b) 0 yıldızlı bir depoda 8 vaka dokümanın içinde kalıyor, (c) aracın kendi dokümanı "genel tespit veya yanlış-pozitif oranı yok" diyor — yani güven açığı yazılı.

Öneri iki izli:

1. **v0.6 — Kanıt derinliği (kod, küçük):** flake'i *deterministik* hale getiren `--bubble` doğrulaması (spike'ı çalıştı), race raporunu yapılandırılmış bulguya çevirme (mevcut plandaki A1) ve yeşil koşular için Wilson üst sınırı. Lint köprüsü (plandaki A2) **ertelenir**: 700–900 satır, 3–4 PR, sıfır yeni kanıt.
2. **90 günlük kanıt kampanyası (kod değil):** CLA/DCO imzalanmayan projelerde 2 yeni merge, 10 vakalık tek komutla çalışan benchmark, 10 temiz tarama, 1 amiral vakası. "Öne çıkma" buradan gelir; özellikten değil.

Üç sayı bu kararı taşıyor: **flakes'in %45'i async-wait** (Luo 2014), **vakaların %58'inde test kodu + CI logu nedeni vermiyor** (arXiv 2607.09345, 2026) ve **0/3 yeşil koşu, düzeltme iddiası için hiçbir şey eler** (95% üst sınır %63).

---

## 2. Sorunun büyüklüğü — sayılarla

### 2.1. Endüstri ölçümleri

| Ölçü | Değer | Kaynak | Güven |
|---|---|---|---|
| Testlerin flaky oranı (Google) | ~%16 | Micco, Google Testing Blog 2016 | ✅ |
| Koşuların flaky oranı | ~%1,5 | aynı | ✅ |
| Pass→fail geçişlerinin flake olma oranı | ~%84 | aynı | ✅ |
| Flake yeniden koşularına giden CI compute | %2–16 | aynı (GTAC 2016 konuşması) | 🟡 |
| Unit test flakiness alt sınırı (Meta) | <%1; bazı e2e framework'lerde ~%10 | Machalica vd., Meta Engineering 2020 | ✅ |
| Test-order bağımlılığı (açık kaynak) | ~%12 (Luo), %50,5 (Lam 2020 veri seti) | Luo vd. FSE 2014; Lam vd. ICSE 2020 | ✅ |
| Microsoft'ta order flakiness | %0 — CI hep aynı sırada koşuyor | Lam vd. 2020 | ✅ |

Lam bulgusu ürün açısından kritik: order flakiness testin değil, **koşu düzeninin** özelliği. Aynı test seti sabit sırada yeşil, karışık sırada kırmızı olabiliyor. Bizim `order` sınıfı tam bu boşluğu hedefliyor — ama büyük projelerin çoğu varsayılan olarak sabit sırada koşuyor.

### 2.2. Gerçek depolarda açık flake yükü (7 Aralık 2026)

| Depo | Açık flake issue | Ömür boyu | Not | Güven |
|---|---|---|---|---|
| kubernetes/kubernetes | 68 (`kind/flake`) | 4.752 | Son metrik penceresi (haftalık dosya): 1.565 job'un 525'inde flake, toplam 1.407 olay, 557 farklı test | ✅ |
| cockroachdb/cockroach | 185 (`C-test-failure`) / 1.058 ("test failure" araması) | — | Unit örnekleri: `kv/kvserver`, `sqlproxy` | ✅ |
| golang/go | 534 ("flake") | — | — | ✅ |
| tailscale/tailscale | 10 | — | En eskisi 2021; yıllanmış issue'lar | ✅ |
| moby/moby | 113 ("flaky") | — | 2016'dan beri açık vakalar var | ✅ |
| istio/istio | 4 ("flaky") | 432 | Etiket sorgusu ile arama farklı sonuç veriyor | 🟡 |
| GitHub geneli, Go | 7.701 açık | 61.451 | `flaky test language:go` | ✅ |

Kubernetes'in haftalık metrik dosyası (`flakes-latest.json`, 1.565 job) ayrıştırıldığında: 268 job test adı taşıyor, 119 farklı **unit-test** adı flake veriyor. En sık unit flake'ler:

| Test | Haftalık olay |
|---|---|
| `[sig-node] k8s.io/kubernetes/pkg/kubelet prober` | 10 |
| `k8s.io/apimachinery/pkg/runtime/serializer cbor` | 8 |
| `test/integration/scheduler/podgroup topology_aware_scheduling` | 6 |
| `test/integration daemonset` | 6 |
| `k8s.io/apiserver/pkg/server/filters` | 6 |

Yani "büyük projede flake" soyut değil: haftada 10 kez aynı paket, aynı test. Ve Kubernetes topluluğu bunu açıkça on-ramp ilan ediyor: *"Fixing flakes is a quick way to gain expertise and community goodwill"* (kubernetes/community, flaky-tests.md, ✅). Ayrıca **zero-flake politikası** var: test job'ları otomatik retry edemez (2019'dan beri, 2023'te teyit).

### 2.3. Neden mevcut araçlar bu yükü çözmüyor

| Araç / sınıf | Ne yapıyor | Eksik kalan | Bakım |
|---|---|---|---|
| BuildPulse | JUnit geçmişinden tespit, sıralama, karantina API'si | Nedeni ve minimal witness'ı üretmiyor; SaaS, $99–499/ay | Aktif (✅ fiyat sayfası) |
| Trunk Flaky Tests | Aynı sınıf: JUnit upload, karantina, exit-code override | Yerel, hesapsız, kanıt üretimi yok | Aktif (✅ doküman) |
| `gotestsum --rerun-fails` | Düşen testi tekrar koşar | Flake depoda kalır | Aktif |
| Flakeguard (Go, OSS) | detect + guard + quarantine | **Arşivlenmiş**, 0 yıldız | Ölü (✅ API) |
| `go test -count=100` / `-shuffle` | Kırmızı log üretir | Açıklama ve kalıcılık yok | Çekirdek |
| `testing/synctest` | Zaman/async testini deterministik yapar | Flake'i bulmaz, witness üretmez, mevcut testi dönüştürmez | Go 1.25+ çekirdek |
| **go-flake-hunter** | Flake → witness → kalıcı test | Ölçek kanıtı, async sınıfı, büyük proje giriş kapısı | v0.5.2 |

Boşluk net: tespit ve karantina dolu; **"gözlenen flake'i deterministik ve kalıcı bir kanıta çevirme"** boş. Üstelik 2026 tarihli arXiv çalışması bu boşluğu ölçüyor: test kodu + CI logu, doğrulanmış 86 e2e flake'in yalnızca **%42'sinde** nedeni veriyor; %58'i ek yürütme kanıtı istiyor (✅ abstract). Bizim ürünümüz tam o %58'in aracı; ama bunu iddia etmek için kanıt hacmi gerekiyor.

---

## 3. Kök neden dağılımı ve ürün sonucu

Luo vd. (FSE 2014, 201 commit): async-wait %45, concurrency %20, test-order %12, resource leak %7, network %6, time %2, I/O %2, randomness %2.

Bunun bizim dört sınıfa izdüşümü:

| Kök neden | Bizim sınıf | Kapsama | Yorum |
|---|---|---|---|
| async-wait %45 | repeat / parallel (kısmen) | ⚠️ | Flake'i bazen bulur; **deterministik kanıt üretmez** |
| concurrency %20 | parallel | ✅ | `-parallel` witness'ı var |
| order %12 | order | ✅ | ddmin ile 1-minimal; en güçlü taraf |
| resource leak %7 | (yok) | ❌ | Goroutine leak tespiti yok; synctest bubble'ı bunu yan ürün olarak gösteriyor |
| network/time/I/O %12 | env (kısmen) | ❌ | Kontrol edilmiyor; dürüstçe reddediliyor |
| repeat (her sınıfta) | repeat | ✅ | `-count=N` |

Yani pazarın en büyük dilimi (async %45) bizim en zayıf dilimimiz. Ama bu bir "yeni motor yaz" sorunu değil: Go 1.25'te `testing/synctest` tam bu iş için standart kütüphaneye girdi ve **mevcut testi bubble'a almak** 3 satır. Eksik olan, bunu bir flake witness'ına bağlayıp "bu witness bubble içinde N/N deterministik" diyebilmek.

### 3.1. Yerel spike (7 Aralık 2026, macOS ARM64, Go 1.27.4)

Amaç: "bubble, flake'i deterministik yapar" mekanizmasını ölçmek.

- Gerçek saatli senaryo: 1 ms timeout vs 5 ms sleep → 200/200 fail (bu bir *flake* değil, kırık test; mekanizma kanıtı için yeterli).
- Aynı test `synctest.Test` içinde: `-count=5` ile 5/5 fail, aynı satırda; goroutine sızıntısı olan varyantta `panic: deadlock: main bubble goroutine has exited but blocked goroutines remain`.
- Sızıntısız kontrol varyantı: bubble içinde 5/5 deterministik fail.

Sonuç: **mekanizma ✅**, "gerçek nadir flake bubble'da deterministik olur" **🔴 doğrulanmadı**. Bu ayrım raporda korunuyor; ürün iddiası da bu ayrımla yazılmalı.

---

## 4. Fırsat havuzu

Problemler çözümlerden ayrı; her satır bir ürün değil, bir boşluk.

| # | Problem | Kim / sıklık | Kanıt | Mevcut çözüm | Kalan boşluk | Olası ürün |
|---|---|---|---|---|---|---|
| 1 | Async-wait flake'i nadir ve tekrar üretilemez | Go unit testleri; kök nedenlerin %45'i | Luo 2014 ✅ | `-count`, synctest (elle) | Otomatik tespit + bubble'a lift + kalıcı test | `--bubble` |
| 2 | Race raporu yapılandırılmamış, witness'a bağlanmıyor | k8s unit, her `-race` kullanıcısı | Plandaki A1 ✅ | `go test -race` metni | İki erişim konumu + capsule alanı | Race bulgusu |
| 3 | "Düzeldi" kararı istatistiksel değil | Her `replay`/`compile --verify` kullanıcısı | 0/3 → %63 üst sınır ✅ | "may already be fixed" | Wilson üst sınırı + N seçimi | Yeşil güven |
| 4 | Ginkgo suite'lerinde sıra bağımlılığı | k8s, kueue, cilium, argo (e2e) | 4.752 issue ✅ | `--seed`, `--randomize-all` | Minimal spec kümesi + seed witness | Ginkgo modu |
| 5 | CI logu JUnit; `repro --from-json` yalnız `go test -json` | BuildPulse/Trunk kullanıcıları | Ürün dokümanları ✅ | gotestsum → JUnit | JUnit'ten suspect çıkarma | `--from-junit` |
| 6 | Goroutine sızıntısı flake'e dönüşüyor | Unit + integration | Luo %7; spike ✅ | goleak (elle) | Witness sırasında kanıt | Leak notu |
| 7 | Timeout flake'i "incomplete" görünüyor | Uzun paketler | Issue #55 ✅ | `--run-timeout` | Ayrı sınıf + rapor | Timeout sınıfı |
| 8 | Flake'in hangi commit'te girdiği bilinmiyor | Bakımcılar | k8s issue'ları | `git bisect` (elle) | Witness'ı commit aralığına bağlama | Bisect yardımı |
| 9 | Karantina kültürü var, kanıt yok | k8s `[Flaky]`, Trunk/BuildPulse | k8s dokümanı ✅ | Etiket + SaaS | Kanıtla karantinadan çıkarma | Rapor formatı |
| 10 | Temiz repolarda yanlış pozitif oranı bilinmiyor | Aracın kendisi | README itirafı ✅ | — | Ölçülmüş benchmark | Benchmark |
| 11 | Cross-process (dosya/port) flake'leri | e2e, paralel CI | `--polluter-pkg` ✅ | İki aşamalı koşu | Cluster/dış servis yok | Kapsam dışı |
| 12 | Flake trendi / sahiplik | Platform ekipleri | BuildPulse | SaaS panoları | Yerel, hesapsız | — (dolu) |

12 satırın 5'i ürün, 3'ü ölçüm/kanıt, 2'si kapsam dışı, 2'si dolu pazar. En değerli üç satır: #1, #2, #3 — hepsi mevcut mimariye küçük ekleme.

---

## 5. Adaylar ve skorlar

Ağırlıklar: doğrulanmış problem 20, özgünlük 20, küresel ihtiyaç 15, organik keşif 15, sürdürülebilirlik 10, derinlik 10, solo-MVP 10. Skorlar kanıta dayalı yargı; ±1 gürültü.

| Aday | Problem | Özgünlük | İhtiyaç | Keşif | Sürdür. | Derinlik | MVP | Toplam | Sınıf |
|---|---|---|---|---|---|---|---|---|---|
| A. Bubble determinism (`--bubble`) | 17 | 18 | 14 | 12 | 8 | 9 | 8 | **86** | A |
| B. Ginkgo seed witness | 19 | 17 | 14 | 13 | 7 | 9 | 3 | **82** | B |
| C. Race bulgusu (A1) | 13 | 11 | 12 | 8 | 9 | 8 | 10 | **71** | B |
| D. Yeşil güven (Wilson) | 12 | 13 | 10 | 6 | 9 | 5 | 10 | **65** | B |
| E. JUnit giriş kapısı | 11 | 6 | 12 | 10 | 8 | 4 | 9 | **60** | C |
| F. Lint köprüsü (plandaki A2) | 6 | 3 | 6 | 4 | 5 | 4 | 6 | **34** | D |

### A. Bubble determinism — kazanan

**Tek cümle:** Bulunan witness'ı `synctest.Test` bubble'ına alıp N/N deterministik fail ediyorsa bunu kanıt olarak kaydet; `compile` bu durumda bubble regression'ı üretsin.

- **Problem:** async-wait flake'i (kök nedenlerin %45'i) tekrar üretilemiyor; kullanıcı `-count=100` ile log topluyor. synctest var ama mevcut testi bubble'a almak elle yapılan, bilinmeyen bir iş.
- **Kanıt:** Luo %45 ✅; synctest GA ✅; spike mekanizması ✅; gerçek flake liftability 🔴.
- **Rakipler:** goleak (sızıntı), synctest (çekirdek), BuildPulse/Trunk (tespit). Hiçbiri "flake → bubble witness → kalıcı test" zincirini kurmuyor.
- **Mekanizma:** witness adımları aynı harness şablonuyla, `synctest.Test(t, func(t){...})` gövdesinde yeniden yazılır; N kez koşulur; N/N fail → `witness.bubble=true`.
- **MVP sınırı:** Yalnız `repro`/`hunt --bubble` (varsayılan kapalı). Yeni exit code yok. Ağ/DB/gerçek I/O bubble'a alınmaz; alınamayan vaka "not liftable" diye raporlanır. Ginkgo yok. Otomatik düzeltme yok.
- **Risk:** bubble semantiği testi değiştirir; "deterministik" iddiası "kök neden" diye okunmamalı. Azaltma: etiket, N/N şartı, negatif fixture.

### B. Ginkgo seed witness — ertelenir (kapılı)

**Neden cazip:** Kubernetes/kueue/cilium/argo e2e'nin tamamı Ginkgo; haftalık top flake listesinin büyük kısmı Ginkgo suite'leri. **Neden şimdi değil:** witness "seed + focus komutu" olur, **Go test dosyası olamaz** — ürünün kimliği ("kalıcı, derlenebilir regresyon") parçalanır. Spec keşfi, focus regex kaçışı, Ordered/Serial semantiği ve `-p` dağıtımı ayrı bir alt sistem. Tahmini 1.200+ satır, solo için çeyrek. Kapı: hedef repolarda Ginkgo-dışı erişilemeyen ≥3 vaka + kullanıcı talebi.

### C. Race bulgusu (mevcut A1) — ikinci sıra

Mevcut planda doğru önceliklendirilmiş: `-race` zaten koşuyor, rapor metni atılıyor. 300–400 satır, 1–2 PR, yeni bilgi üretiyor. Bubble ile aynı capsule/report altyapısını paylaşır; birlikte "kanıt derinliği" sürümü olur.

### D. Yeşil güven — ucuz ve dürüst

`replay` "never reproduced — may already be fixed" diyor; 0/3 koşuda 95% üst sınır **%63**. Yani mevcut mesaj, istatistiksel olarak neredeyse hiçbir şey söylemiyor. Wilson üst sınırını yazdırmak ~150 satır. Yeni kod değil, mevcut `Wilson95` alanının yeşil tarafa uygulanması. `--green N` ile N seçilebilir (0/73 → <%5, 0/381 → <%1).

### E. JUnit giriş kapısı — ertelenir

BuildPulse/Trunk kullanıcılarının elinde zaten JUnit var; `repro --from-junit` adoption'ı artırır ama commodity. Ayrıca `go test -json` zaten CI'da üretilebiliyor (gotestsum). Küçük ama sığ; B ile aynı kapıya bağlı.

### F. Lint köprüsü — yapılmasın (şimdilik)

`docs/GO-TOOLKIT-IMPLEMENTATION-PLAN.md` A2: 700–900 satır, 3–4 PR, yeni `internal/golangci` adaptörü. Karşılığı: golangci-lint'in kendi JSON'u + `--new-from-rev` + SARIF'i. Yeni kanıt sıfır; ürünün tezi "tespit dolu, kanıt boş" iken tespit tarafına yatırım. A1 (race) planda kalır; A2 ertelenir.

---

## 6. Red team

On iki itiraz.

**En güçlü karşı argüman:** async flake'lerin çoğu ağ/DB/zaman gibi gerçek I/O'ya bağlı; `synctest` bubble'ı I/O'yu "durably blocking" saymadığı için bu testler bubble'a alınamaz. Yani özellik, pazarın en büyük diliminde değil, yalnız unit-level alt kümesinde çalışabilir. Bu doğruysa "async'i çözdük" iddiası şişer.

Buna karşı üç şey söylenebilir: (1) k8s'in haftalık top unit flake'leri (`pkg/kubelet prober`, `apimachinery serializer`, `apiserver filters`) ağ/DB değil, zamanlama; (2) bubble alamadığı vakayı "not liftable" diye raporlamak da bir kanıttır — kullanıcıyı yanlış yola sokmaz; (3) özellik yalnız lift edilebilenlerde değer üretse bile, o alt küme unit test flake'lerinin önemli bir kısmı. Yine de karar ölçümle verilmeli: **10 gerçek async vakası örnekle; <2 lift olursa dur.**

| # | İtiraz | Cevap | Kalan risk |
|---|---|---|---|
| 1 | Problem gerçek mi? | Evet: haftada 1.407 k8s flake olayı, 61.451 Go issue, %45 async | — |
| 2 | Kullanıcı workaround'da kalır mı? | `-count=100` + log okuma acı veriyor; bubble elle yapılıyor ama bilinmiyor | Alışkanlık direnci |
| 3 | Mevcut aracın özelliği mi? | synctest çekirdek, goleak sızıntı; "flake→bubble witness→kalıcı test" yok | Go ekibi benzerini ekleyebilir (12+ ay) |
| 4 | Tek kişi bakabilir mi? | Evet: 1 şablon + 1 koşu yolu + rapor alanları; yeni bağımlılık yok | Race + bubble aynı sürümde şişebilir |
| 5 | Neden katkı gelsin? | Go-native, sıfır bağımlılık, fixture'lar kolay; "deflake PR" somut ödül | Topluluk 0 yıldızda görünmez |
| 6 | Yanlış pozitif? | "Lift edildi" der, "kök neden" demez; N/N şartı; negatif fixture | Bubble semantiği farklı davranabilir |
| 7 | Testler kırılgan olur mu? | Bubble testleri *daha az* kırılgan (sahte saat) | Paralel sınıf bubble'a alınmıyor |
| 8 | Bakım yükü? | synctest API'si Go 1.25'te sabit; şablon küçük | Go 1.25 altı hedef repo → exit 5 |
| 9 | Dağıtım? | Tek binary; yeni modül yok | — |
| 10 | Lisans/hukuk? | Apache-2.0; üretilen kod kullanıcının | — |
| 11 | Rakip kopyalar mı? | BuildPulse/Trunk SaaS ve geçmişe dayalı; yerel witness üretmiyorlar | 6–12 ay sonra "synctest önerisi" ekleyebilirler |
| 12 | Ölçek? | Bubble koşuları ucuz (gerçek uyku yok) | 10 koşu × paket sayısı bütçesi |

**Öldürme kriterleri (sayısal):**
- 10 gerçek async vakasının <2'si bubble'da N/N fail ediyorsa → özellik MVP'de durur, negatif sonuç yayınlanır.
- 3 fixture'dan biri 3 OS'ta kararsızsa → tasarım hatası; dur.
- `--bubble` kapalıyken herhangi bir çıktı bayt değişiyorsa → geri al.
- 10 temiz taramada 1'den fazla yanlış bulgu çıkarsa → kampanya durur, önce yanlış pozitif ayıklanır.

---

## 7. Kazanan tasarım — v0.6 "Kanıt derinliği"

Üç parça, tek sürüm: **bubble doğrulaması** (amiral), **race bulgusu** (A1), **yeşil güven** (küçük). Hepsi mevcut capsule/report/compile hattına eklenir; yeni komut yok, yeni exit code yok.

### 7.1. Mimari

```
repro/hunt --bubble
      │
      ▼
  probe (repeat/order/env)  ──►  Witness (kind, steps, flags)
      │                              │
      │                              ▼
      │                    harness.RenderBubble(steps)   ← yeni şablon
      │                              │
      │                              ▼
      │                    Runner.Run × N (budget.Spend)
      │                              │
      │            ┌─────────────────┼──────────────────┐
      │            ▼                 ▼                  ▼
      │        N/N fail        deadlock panic       pass/mixed
      │            │                 │                  │
      │            ▼                 ▼                  ▼
      │   witness.bubble=true   evidence.leak      note: not liftable
      │            │
      ▼            ▼
  capsule ──► compile: bubble regression (build-tagged)
         └──► replay: aynı bubble şablonunu yeniden kurar
```

### 7.2. Modüller

| Modül | Değişiklik | Satır (tahmin) |
|---|---|---|
| `internal/harness` | `RenderBubble` şablonu; sınıf→gövde eşlemesi | ~120 |
| `internal/probe` (veya `cli` koşu yolu) | witness sonrası bubble doğrulama adımı; N/N kuralı | ~150 |
| `internal/domain` | `Witness.Bubble`, `Witness.BubbleRuns`; `Evidence.Leak` | ~30 |
| `internal/gotest` | panic metninden leak sınıflandırma (mevcut stderr tamponu) | ~60 |
| `internal/compile` | bubble gövdesi + `--verify` aynı şablon | ~120 |
| `internal/report` | text/markdown/json/sarif notları | ~80 |
| `internal/cli` | `--bubble`, `--bubble-runs` (varsayılan 10) | ~40 |
| `internal/cli/doctor` | hedef `go.mod` ≥1.25 kontrolü (bubble için) | ~40 |
| testler + fixture'lar | lift / leak / no-lift / şema | ~250 |
| **Toplam** | | **~900** |

Plandaki A1 (race) ayrı PR: ~300–400 satır. Yeşil güven: ~150.

### 7.3. Veri modeli (additive, şema bump'ı yok)

```go
type Witness struct {
    // mevcut alanlar…
    Bubble     bool `json:"bubble,omitempty"`      // synctest bubble'ında doğrulandı
    BubbleRuns int  `json:"bubbleRuns,omitempty"`  // kaç koşunun kaçı fail
}

type Evidence struct {
    // mevcut alanlar…
    Leak *LeakNote `json:"leak,omitempty"` // bubble deadlock: ham kanıt, iddia değil
}
```

Eski capsule'lar okunur; `bubble` yoksa çıktı bayt-aynı. `kind` değişmez: bubble bir *doğrulama biçimi*, yeni bir flake sınıfı değil.

### 7.4. CLI yüzeyi

```
hunt  [--bubble] [--bubble-runs N]   # varsayılan kapalı, N=10
repro [--bubble] [--bubble-runs N]
compile [--verify]                    # capsule'daki bubble alanını okur; yeni flag yok
replay                                # aynı
```

Desteklenen sınıflar: `order`, `repeat`, `env`. `parallel` → mevcut `ErrUnsupportedTest` (exit 5) + açık mesaj ("paralel witness bubble'a alınmıyor; gerekçe: t.Parallel + sahte saat etkileşimi doğrulanmadı"). Hedef modül `go <1.25` → exit 5, mesaj.

### 7.5. Hata kodları

Yeni kod yok. Bubble bir *kanıt* adımı; başarısızlığı witness'ı geçersiz kılmaz:

| Durum | Davranış |
|---|---|
| Bubble N/N fail | capsule'a `bubble:true`; exit değişmez |
| Bubble pass/mixed | `note`; exit değişmez |
| Bubble deadlock panic | `evidence.leak`; exit değişmez |
| Sınıf/destek yok | exit 5 (`ErrUnsupportedTest`) |
| Hedef Go <1.25 | exit 5, doctor'da önceden uyarı |
| Bubble sırasında build hatası | exit 6 (mevcut) |

### 7.6. Performans bütçesi

Her bubble koşusu bir `Spend(1)`. Sahte saat gerçek uykuyu kaldırdığı için koşu başına maliyet test binary başlatma + test gövdesi. `--fast` ile 10 koşu tipik olarak <1 s; bütçe `--budget`/`--timeout` ile aynı. Ölçüm: fixture'da 10 koşu wall time; rapor sayıyı yazar, iddia etmez.

### 7.7. Test stratejisi

| Katman | Kontrol |
|---|---|
| FakeRunner | Bubble adımı aynı runner'ı sarar; şablon içeriği ve koşu sayısı assert edilir |
| Fixture `async-lift` | Zamanlama kaynaklı fail; bubble'da N/N |
| Fixture `async-leak` | Goroutine sızıntısı; bubble panic → `leak` kanıtı, sınıf iddiası yok |
| Fixture `async-no-lift` | Gerçek I/O'ya bağlı; bubble'da lift olmuyor → dürüst "not liftable" |
| Golden | Bubble şablonu bayt karşılaştırması |
| Şema | Eski capsule fixture'ları; bubble yokken bayt-aynı çıktı |
| Platform | linux/macos/windows; synctest üçünde de var |
| Negatif | `--bubble` kapalıyken tüm mevcut testler değişmeden geçer |
| Self-hunt | Araç kendi reposunda temiz kalır |

### 7.8. On sıralı görev

| # | Görev | Çıktı | Kabul |
|---|---|---|---|
| 1 | `domain` alanları + şema testi | `bubble`, `bubbleRuns`, `leak` | Eski capsule okunur; kapalıyken bayt-aynı |
| 2 | `harness.RenderBubble` + golden | Şablon | `order` ve `repeat` gövdeleri derlenir |
| 3 | Bubble koşu yolu + `--bubble` | `hunt`/`repro` | N/N kuralı; `Spend(1)`/koşu |
| 4 | Leak sınıflandırma | `evidence.leak` | Panik metni ham saklanır; çökme yok |
| 5 | `compile` bubble gövdesi + `--verify` | Üretilen test | Kırmızı doğrulanır; exit 3 korunur |
| 6 | Rapor yüzeyleri | text/md/json/sarif | Dört formatta not; SARIF şeması geçer |
| 7 | `doctor` Go sürüm kapısı | Uyarı | <1.25'te açık mesaj, exit 5 |
| 8 | Fixture'lar (lift/leak/no-lift) | 3 modül | 3 OS'ta yeşil |
| 9 | Race bulgusu (A1) | `Finding` | İki erişim konumu; parse edilemeyen ham |
| 10 | Yeşil güven + doküman/CHANGELOG | Wilson üst sınırı | 0/3 → %63 yazar; README iddiası ölçülü |

### 7.9. Faz kapıları ve takvim

| Faz | Ölçülebilir bitiş |
|---|---|
| P0 (bitti) | Spike: bubble mekanizması + leak panic yerelde ✅ |
| P1 PoC | 3 fixture 3 OS'ta yeşil; kapalıyken bayt-aynı; `make test` yeşil |
| P2 MVP | `repro --bubble` + `compile` bubble + doküman; **10 gerçek async vakasında ≥2 lift**; yoksa dur |
| P3 Stabil | Race + yeşil güven; şema denetimi; self-hunt temiz; `make lint` yeşil |
| P4 Ekosistem | 2 merge + 10 vakalık benchmark sayfası |

Tek geliştirici, yarı zamanlı (~10 saat/hafta): P1–P2 **4–5 hafta**, P3 **+2 hafta**, P4 **+4 hafta**. Tam zamanlı karşılığı: P1–P3 **~2,5 hafta**. Tahminler spike'ın gerçek çıktısına dayanıyor; yeni motor yok.

---

## 8. "Öne çıkma" planı — kanıt kampanyası

Kod tek başına görünürlük üretmiyor. 0 yıldızlı bir depoyu öne çıkaran şey, **tanınmış projelerde kabul edilmiş minimal witness'lar ve tekrarlanabilir bir benchmark**. Kubernetes'in kendi dokümanı bunu on-ramp olarak yazıyor; bizim jamf-cli vakası (1.873 test → 1 polluter) tam bu formatta.

### 8.1. Kural: CLA/DCO imzalanmaz

Kalıcı kural: hukuki sözleşme imzalanmaz. Bu, PR hedeflerini belirliyor. Doğrulanan durum:

| Depo | Katkı şartı | PR? | Kanıt |
|---|---|---|---|
| kubernetes, etcd, istio, cilium, prometheus, containerd, argo | CNCF CLA | **Hayır** (yalnız issue'ya kanıt yorumu) | 🟡 topluluk dokümanı |
| tailscale/tailscale | DCO | **Çelişki** — kural DCO'yu da kapsıyor, ama `emrelab` imzalı 2 PR merge (#22408, #22427) | ✅ CONTRIBUTING + API |
| caddyserver/caddy | CLA | Hayır | ✅ CONTRIBUTING |
| go-git/go-git, nats-io/nats-server | CLA/DCO metni var | Hayır | ✅ CONTRIBUTING |
| restic/restic, rclone/rclone, pocketbase/pocketbase | CLA/DCO metni bulunamadı | **Aday** (PR öncesi teyit) | ✅ CONTRIBUTING |
| moby/moby | DCO | Hayır | 🟡 bilinen |

Tailscale çelişkisi açık karar gerektiriyor: DCO `Signed-off-by` bir *sertifika*, imzalı sözleşme değil. Kural "sözleşme imzalanmaz" ise DCO kabul edilebilir; "DCO da yasak" ise geçmiş PR'larla çelişir. Bu netleşmeden yeni PR gönderilmemeli. (Raporun açık sorusu.)

CNCF projelerinde kod PR'ı yok ama **issue'ya kanıt yorumu** CLA gerektirmiyor: witness, komut, kırmızı regresyon, ölçüm. Bu, "gerçek büyük projedeki sorunu çözme"nin kurala uyan biçimi — düzeltmeyi proje sahibi yazar.

### 8.2. Vaka protokolü (her vaka için)

1. Açık flake issue'sunu seç; düzeltme commit'i veya taban commit'i pinle.
2. O commit'te temiz checkout; test gövdesi değiştirilmez.
3. `repro --from-json` (CI logu varsa) veya `repro <pkg> <Test>`; witness'ı küçült.
4. `compile --verify` → kırmızı kanıt; sonra upstream patch varsa uygula → aynı regresyon yeşil.
5. Issue'ya yorum: witness zinciri, tam komut, sürüm/commit, kırmızı→yeşil kanıt. Teşhis iddiası yok; "gözlem" dili.
6. CLA/DCO yoksa: yalnız test dosyasına dokunan minimal PR + regresyon; varsa: yorumda kal.

### 8.3. 90 gün

| Hafta | İş | Ölçü |
|---|---|---|
| 1–2 | Benchmark: 8 mevcut vaka + 2 yeni = 10 pinli vaka; 10 temiz tarama; tek komut (`scripts/verify-real-world.sh` genişletme); JSON+MD çıktı | 10/10 vaka tek komutla; 3 OS |
| 3–6 | CLA'sız 3 aday repo tara (restic/rclone/pocketbase/jamf-cli/slug/cliproxy); en az 2 vaka | 2 witness, 1 merge hedefi |
| 7–8 | k8s salt-okunur amiral vakası: `pkg/kubelet prober` (haftada 10 olay) veya `apimachinery serializer cbor` (8) | Issue'ya kabul edilen kanıt yorumu |
| 9–12 | Vaka çalışması + README/basın: "1.407 haftalık flake olayından tek witness'a" | 1 yazı, 1 güncellenmiş README |

Kampanya metrikleri: merge sayısı (hedef 2), kabul edilen kanıt yorumu (1), benchmark vaka sayısı (10), temiz tarama (10), issue→witness medyan süresi (<2 saat), komutun 3 OS'ta tekrarlanabilirliği.

Kampanya öldürme kriteri: 3 aday reponun hiçbirinde 2 hafta içinde tekrarlanabilir witness yoksa → yalnız benchmark yayınlanır; yeni vaka avı durur.

### 8.4. README iddiası (bugünkü hali zayıf)

Bugünkü README "8 gerçek vaka" diyor ama sayı ve sonuç öne çıkmıyor. Öneri: ilk ekran

> 8 pinli upstream flake, 2 merge edilmiş deflake PR'ı (tailscale), 10 vakalık tek komut benchmark, sıfır bağımlılık. Flake'i bulur, minimal witness'a indirir, kalıcı Go testi üretir.

Sayılar ölçülmeden yazılmaz; benchmark bitmeden bu cümle kurulmaz.

---

## 9. Mevcut planla fark (GO-TOOLKIT v2)

`docs/GO-TOOLKIT-IMPLEMENTATION-PLAN.md` (24 Kasım 2026) doğru bir disiplinle yazılmış; bu rapor onu çürütmüyor, **sırasını** değiştiriyor.

| Plan kalemi | Bu raporun kararı | Gerekçe |
|---|---|---|
| A0 karar kaydı | Kalır | Ucuz, gerekli |
| A1 race kanıtı | **Kalır, ikinci sıra** | 300–400 satır, yeni bilgi; bubble ile aynı altyapı |
| A2 lint köprüsü | **Ertelenir** | 700–900 satır, 3–4 PR; golangci'nin JSON/SARIF/`--new-from-rev` çıktısını tekrar basar; yeni kanıt yok |
| A3 baseline ölçümü | A2'ye bağlı olduğu için düşer | Ölçülecek yeni davranış kalmıyor |
| A4 doctor/offline | Kısmen kalır | Bubble için Go sürüm kapısı eklenir |
| A5 ikinci motor (actionlint) | Kapı korunur | Talep yok |
| A6 ertelenen modüller | Kapı korunur | Talep yok |
| — | **Yeni: bubble doğrulaması** | Planda yok; en büyük kök-neden dilimi (%45) ve Go 1.25 synctest |
| — | **Yeni: yeşil güven** | Planda yok; mevcut "may already be fixed" mesajı istatistiksel olarak boş |

Planın kendi kuralı ("değer katmıyorsa genişletme") bu değişikliği destekliyor. Tek itiraz: bubble, planın "yeni motor yok" çizgisinin dışına çıkmıyor — yeni bir süreç/analiz motoru değil, mevcut witness'ın ikinci kez, farklı bir zaman ortamında doğrulanması.

---

## 10. Riskler

| Risk | Etki | Azaltma |
|---|---|---|
| Bubble semantiği testi değiştirir | "Deterministik" iddiası kök neden diye okunur | Etiket + N/N + "not a root cause" dili; negatif fixture |
| Leak panic'i yanlış sahiplenilir | TestMain/arka plan goroutine'i suçlanır | Ham yığın saklanır; "blocked goroutines remain" denir, sahip iddia edilmez |
| Hedef repo Go <1.25 | Özellik o repoda çalışmaz | `doctor` kapısı + exit 5 + açık mesaj |
| 10 vaka örnekleminde <2 lift | Amiral özellik pazar bulamaz | P2 kapısı; negatif sonuç yayınlanır, yatırım durur |
| Race + bubble aynı sürümde | Kapsam şişer, kalite düşer | Ayrı PR; bubble önce, race sonra |
| Benchmark bakımı | Pinli commit'ler çürür | Script + CI job; 6 ayda bir revizyon; başarısız vakayı "blocked" işaretle |
| k8s issue yorumu karşılıksız kalır | Kampanya moral bozar | Tek amiral vaka; kabul edilmezse benchmark'a dön |
| CLA/DCO çelişkisi | Kural ihlali veya geçmişle tutarsızlık | Önce karar; karar yazılı olmadan PR yok |
| README sayıları eskir | Güven kaybı | Sayılar benchmark çıktısından üretilir; "ölçüm tarihi" yazılır |
| Doküman kayması (mevcut) | Depo açıklaması tailscale/etcd diyor, `docs/real-world` demiyor | Tek kaynak: benchmark + real-world README; açıklama ona hizalanır |

---

## 11. Ölçüm protokolü

### 11.1. Bubble (P1–P2)

- 3 fixture × 3 OS (`linux/amd64`, `darwin/arm64`, `windows/amd64`); her biri 20 kez.
- Kaydedilen: lift (N/N), leak panic sayısı, no-lift, wall time, harcanan run.
- Gerçek vaka örneklemi: 10 async sınıflı açık issue (k8s/cockroach/tailscale/etcd unit paketleri), her biri pinli commit'te; lift oranı, süre, engel türü (I/O, TestMain, Go sürümü).
- Rapor: tablo + tek komut; "10/10" gibi sayılar örneklem dir; genel tespit oranı iddia edilmez.

### 11.2. Benchmark (kampanya)

- 10 pinli vaka (8 mevcut + 2 yeni), 10 temiz tarama, tek komut, JSON+MD.
- Kaydedilen: commit, Go sürümü, OS, komut, witness, kırmızı→yeşil, wall time.
- Yayınlanan iddia sınırı: "bu 10 vaka yeniden üretildi; bu 10 temiz tarama sessiz kaldı" — oran değil.
- Yanlış pozitif: temiz taramalarda bulgu sayısı; 1'den fazla ise kampanya durur.

---

## 12. Kapsam ve eksikler

### 12.1. Ne yapıldı

| Alan | Durum |
|---|---|
| Test güvenilirliği / flake kök nedenleri | ✅ 4 kaynak |
| Async/zaman (synctest) | ✅ doküman + yerel spike |
| CI ekonomisi / karantina pazarı | ✅ 2 SaaS + 1 arşiv OSS |
| Framework ekosistemi (Ginkgo, testify) | ✅/🟡 doküman + kaynak |
| Büyük repo yükü (k8s, cockroach, tailscale, moby, istio) | ✅ API + metrik dosyası |
| Ürün/plan karşılaştırması | ✅ mevcut plan + kod okuması |
| Supply chain, veri katmanı, AI-agent altyapısı | 🔴 taranmadı (bu ürünle ilgisiz) |
| HN/Reddit talep madenciliği | 🔴 yapılmadı |
| Canlı büyük-proje async flake reprodüksiyonu | 🔴 yapılmadı (P2'nin işi) |
| Bakımcı görüşmesi | 🔴 yapılmadı |

### 12.2. Doğrulanamayanlar / sınırlar

- Luo ve Lam yüzdeleri PDF'lerden doğrudan değil, iki tutarlı ikincil snippet'ten (🟡). Sıralama ve büyüklük güvenilir; ondalık farklar olabilir.
- k8s `flakes-latest.json` "son hafta" penceresi; tam tanım dosyada yazılı değil (🟡).
- Cockroach sayısı: `C-test-failure` etiketi 185 açık; "test failure" araması 1.058 — arama, etiketsizleri de kapsıyor. Raporda ikisi ayrı yazıldı.
- Istio açık sayısı etiket sorgusuna göre 0–4 arasında değişiyor; ömür boyu 432.
- Tailscale DCO çelişkisi çözülmedi; karar kullanıcıda.
- BuildPulse/Trunk pazar payı ölçülmedi; yalnız özellik ve fiyat doğrulandı.
- Depo açıklaması (`tailscale`, `etcd` diyor) ile `docs/real-world` içeriği uyuşmuyor; hangisinin doğru olduğu bu oturumda doğrulanamadı (tailscale PR'ları API'de var; etcd vakası dokümanda yok).

---

## 13. Açık sorular

1. **DCO kararı:** `Signed-off-by` kabul mü? Tailscale'de 2 merge var; kural "DCO da yasak" diyorsa çelişki yazılı düzeltilmeli.
2. **Bubble varsayılanı:** `--bubble` kapalı kalsın mı, yoksa `hunt` sonrası otomatik mi? (Öneri: kapalı; maliyet ve semantik nedeniyle.)
3. **N=10 yeterli mi?** Deterministik iddia için 10/10; alternatif 20. Ölçüm P1'de netleşir.
4. **Paralel sınıf:** `t.Parallel` + synctest etkileşimi doğrulanmadı; MVP dışı. Doğrulanırsa P3'e eklenir.
5. **Benchmark nerede yayınlanır?** `docs/benchmark/` + README ilk ekran; ayrı site yok (kapsam dışı).

---

## 14. Kaynaklar

1. Micco, J. *Flaky Tests at Google and How We Mitigate Them.* Google Testing Blog, 2016. https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html — ✅ (7 Ara 2026)
2. *GTAC 2016: How Flaky Tests in Continuous Integration.* Konuşma metni (retry oranları). https://youtube.com/watch?v=CrzpkF1-VsA — 🟡
3. Machalica, M. vd. *Probabilistic flakiness: How do you test your tests?* Meta Engineering, 2020. https://engineering.fb.com/2020/12/10/developer-tools/probabilistic-flakiness/ — ✅
4. Luo, Q. vd. *An Empirical Analysis of Flaky Tests.* FSE 2014. https://mir.cs.illinois.edu/lamyaa/publications/fse14.pdf — 🟡
5. Lam, W. vd. *A Study on the Lifecycle of Flaky Tests.* ICSE 2020. https://mir.cs.illinois.edu/winglam/publications/2020/LamETAL20FaTB.pdf — 🟡
6. Gültekin, Ö. O. vd. *How Far Are We from Detecting Flaky Tests? On the Limits of Code-Based Detection.* arXiv 2607.09345, 2026. https://arxiv.org/abs/2607.09345 — ✅
7. Kubernetes Community. *Flaky tests* (zero-flake politikası, `kind/flake`, on-ramp). https://github.com/kubernetes/community/blob/master/contributors/devel/sig-testing/flaky-tests.md — ✅
8. Kubernetes CI metriği: `flakes-latest.json` (1.565 job, 7 Ara 2026 çekimi). http://storage.googleapis.com/k8s-metrics/flakes-latest.json — ✅
9. Kubernetes `kind/flake` sorgusu: 68 açık / 4.752 toplam. https://github.com/kubernetes/kubernetes/issues?q=label%3Akind%2Fflake — ✅ (API)
10. CockroachDB `C-test-failure` sorgusu: 185 açık. https://github.com/cockroachdb/cockroach/issues?q=label%3AC-test-failure — ✅ (API)
11. Tailscale flake issue'ları ve PR'lar: #22408, #22427 (emrelab, merged). https://github.com/tailscale/tailscale/pull/22408 — ✅ (API)
12. Ginkgo: `SuiteConfig` (`RandomSeed`, `RandomizeAllSpecs`), ordering. https://github.com/onsi/ginkgo/blob/v2.32.0/types/config.go — 🟡 (dosya snippet'i)
13. testify/suite: `-testify.m` flag'i. https://github.com/stretchr/testify/blob/v1.11.1/suite/suite.go — ✅
14. Go Blog. *Testing Time (and other asynchronicities).* 2025. https://go.dev/blog/testing-time — ✅
15. `testing/synctest` paket dokümanı (Go 1.25+). https://pkg.go.dev/testing/synctest — ✅
16. BuildPulse fiyatlandırma ve flaky-test dokümanı. https://buildpulse.io/pricing · https://docs.buildpulse.io/flaky-tests — ✅
17. Trunk Flaky Tests: karantina ve CLI. https://docs.trunk.io/flaky-tests/quarantining — ✅
18. smartcontractkit/flakeguard (arşivlenmiş). https://github.com/smartcontractkit/flakeguard — ✅ (API)
19. Proje içi: `docs/real-world/README.md`, `docs/VALIDATION-NOTES.md`, `docs/GO-TOOLKIT-IMPLEMENTATION-PLAN.md`, `internal/cli/repro.go`, `internal/probe/repeat.go`, `internal/domain/capsule.go` — ✅
20. Yerel spike: `$HERMES_SCRATCH/synctest-spike` (Go 1.27.4, darwin/arm64), 7 Ara 2026 — ✅

---

## 15. Tek sayfa özet

| Soru | Cevap |
|---|---|
| Büyük projelerde sorun gerçek mi? | Evet: k8s'in haftalık metrik dosyasında 1.407 flake olayı, 4.752 ömür boyu issue; GitHub'da 61.451 Go flake issue |
| Bugünkü araçlar ne yapıyor? | Tespit + karantina (BuildPulse, Trunk); Go OSS tarafı ölü (Flakeguard arşiv) |
| Boşluk ne? | Flake → minimal witness → **deterministik** ve kalıcı test zinciri |
| En büyük kök neden? | async-wait %45; bizim en zayıf sınıfımız |
| En küçük amiral hamle? | `--bubble`: witness'ı synctest bubble'ında N/N doğrula, bubble regression üret (~900 satır) |
| İkinci hamle? | Race bulgusu (A1, ~350 satır) + yeşil Wilson sınırı (~150) |
| Ne yapılmayacak? | Lint köprüsü (A2), Ginkgo modu (kapı), JUnit (kapı), SaaS/karantina |
| Öne çıkma motoru? | 10 vakalık benchmark + CLA'sız repolarda 2 merge + k8s'te salt-okunur amiral vaka |
| En büyük risk? | Bubble'ın gerçek async vakalarda lift edilememesi; P2'de 10 vaka ile ölçülür, <2 ise durulur |
| İlk komut? | Bu rapor onaylanırsa: P1 — 3 fixture + `RenderBubble` + şema testi; kod yazımı onay sonrası |


