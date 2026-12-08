# Go Toolkit — Uygulama Planı (v2)

**Tarih:** 24 Kasım 2026
**Sürüm:** v2 — v1'in doğrulanmış düzeltmeleri ve güncellenmiş proje bölümü.
**Durum:** Öneri. Bu belge uygulama, commit veya yayınlama yetkisi oluşturmaz.
**Kapsam:** `go-flake-hunter` üzerine, mevcut sözleşmeleri bozmayan modüler analiz katmanı.
**Kapsam dışı:** Mevcut açık hatalar ve flake motorunun açık işleri; bunları proje sahibi yürütüyor.

v1'in ürün fikri korunuyor; iki şey değişti: (1) ilk teslim lint köprüsü değil, race kanıtı; (2) baseline/SARIF/gate için kendi alt sistemimizi yazmadan önce ölçümle karar veriyoruz. Gerekçeler ve kanıtları §2'de.

---

## 1. Karar özeti

Hazır analiz motorlarını kullanacağız. Kendi yatırımımızı motorların **vermediği** üç şeye yapacağız:

1. **Kanıt:** bulgunun tekrar üretilebilir bir witness'a bağlanması.
2. **Kapsam dürüstlüğü:** analizin tamamlanıp tamamlanmadığının bulgu sayısından bağımsız gösterilmesi.
3. **Tek belge:** aynı çalıştırmanın makine-okur tek çıktı vermesi (mevcut `hunt` sözleşmesiyle aynı disiplin).

İlk teslim **A1 (race kanıtı)**. Bu projenin rakipsiz olduğu yer, bulgunun minimize edilmiş bir witness'a bağlanması. Lint köprüsü (A2) ikinci sırada, çünkü çıktısı büyük ölçüde golangci-lint'in kendi JSON'u + kendi diff filtresi.

İlk sürümün başarısı motor sayısıyla ölçülmez; "kullanıcı tek komutla çalıştırdı, bulgunun kaynağını ve kapsamın tamamlanıp tamamlanmadığını gördü, aynı çalışmayı tekrarladı" ile ölçülür.

---

## 2. v1 → v2 değişiklik tablosu

| # | Konu | v1'de | v2'de | Gerekçe (doğrulanmış kanıt) |
|---|---|---|---|---|
| 1 | İlk teslim | Lint dilimi (v1 Aşama 2) | Race kanıtı (§8, A1) | Race altyapısının yarısı var: `internal/probe/race.go:30-60` witness'ı `-race` ile doğruluyor, `Flags.Race` kanıt olarak tutuluyor. Eksik olan tek şey `DATA RACE` raporunun yapılandırılması. Lint dilimi yeni süreç katmanı + adaptör + rapor ister: aynı değer için ~3 kat kod. |
| 2 | Aşama sırası | Lint → baseline → SARIF → race | Race → lint → ölçüme bağlı karar | v1, farklılaştığı yeteneği 6. aşamaya koymuş; o noktaya kadar 5 aşama köprü inşası var. |
| 3 | Exit code | Bulgu gate'i = **1** | Bulgu gate'i = **8** (yeni sentinel) | 1 zaten `ExitFlakeFound` (`internal/domain/errors.go:28,36`). `docs/source-of-truth.md:35` "kodlar eklenebilir, yeniden sıralanamaz" diyor; 8 ve 9 boş. Aynı kodu iki anlama vermek, CI'da "flake" ile "lint ihlali"ni ayırt edilemez yapar. |
| 4 | Kendi baseline'ı | v1 Aşama 3'te yazılacak | **Önce ölçüm**; golangci-lint `--new-from-rev`, `--new-from-patch`, `--new-from-merge-base` sunuyor | Kurulu 2.15.0'ın `--help` çıktısı. Kendi baseline'ı ancak bu üç flag ölçülen ihtiyacı karşılamazsa yazılır (D3). |
| 5 | Kendi SARIF'i | v1 Aşama 5'te yazılacak | Mevcut yazıcıya adapte et; motorun SARIF'i varsa onu kullan | `internal/cli/hunt.go:56-57` zaten `--format sarif` + `--sarif <path>`; `internal/report/sarif.go:126` rule id şeması var. Gereken yeni SARIF alt sistemi değil, yeni rule namespace'i. |
| 6 | gosec | Ayrı modül (v1 Aşama 8) | **Ayrı motor değil**; aynı lint motorunda açık bayrak | gosec analizörü kurulu golangci-lint 2.15.0 binary'sinin içinde ama **varsayılan kapalı**: `golangci-lint linters` onu "Disabled by your configuration" altında listeliyor. Güvenlik incelemesi onu `--enable-only=gosec` ile çalıştırmıştı. Yani ikinci binary ve ikinci adaptör gerekmiyor; `lint --enable gosec` yeterli. |
| 7 | Süreç katmanı | Yeni `internal/toolrun/` | `internal/childproc/`'a **çıkarım**, kopya değil | `internal/gotest/command_unix.go:11-20` (Setpgid + grup SIGKILL) ve `command.go:8-14` (`WaitDelay`) sertleştirilmiş kod. Kopyalamak iki ayrı iptal semantiği doğurur; `docs/source-of-truth.md:33-34` tek çağrı noktası invariant'ı koyuyor. |
| 8 | Bütçe | "Duvar saati ayrı ele alınacak" | `context.WithTimeout`; `Budget`'e dokunulmaz | `internal/policy/budget.go:39-58` zaten `MaxRuns` **ve** `MaxWall` taşıyor (`DefaultMaxWall = 5m`). Lint için run sayacı anlamsız; duvar saati için yeni alan gerekmiyor. |
| 9 | Motor matrisi | 11 satır aday | 4 satır gerçek + "talep gelince" listesi | v1 Aşama 7–9'daki 7 modülün hiçbiri ölçülmüş kullanıcı ihtiyacına bağlı değil. Plan kendi §15'iyle çelişiyor ("değer katmıyorsa genişletme"). |
| 10 | "Sıfır bağımlılık" | K1 korunur, yalnız process notu eklenir | **K1 revize edilir**: çekirdek stdlib + sıfır modül bağımlılığı; haricî motorlar isteğe bağlı, ayrı kurulan executable'lardır ve "bağımlılık yok" denmez | `docs/ARCHITECTURE.md:28` K1'i "zero external dependencies (stdlib only in the MVP)" olarak tanımlıyor. Bir executable zorunlu hale gelirse K1 fiilen bozulur; sessizce yapmak yerine invariant yazılı revize edilir. |
| 11 | Doküman yapısı | 17 bölüm düz liste | Kararlar, aşamalar ve kapılar ayrı; her aşama Yapılacaklar / Kabul kriteri / Dosyalar | Kullanıcı formatı. |

**Ölçek notu:** Bu repoda bir alt sistem 450–1.500 satır üretim kodu (report 565, capsule 441, policy 452, gotest 1.352, probe 1.470). v1'in 8 motor + 12 aşama + 9 PR'lık kapsamı bu ölçekte tek geliştirici için 6–10 aylık bir yüzey; A1+A2 ise 3–5 PR.

---

## 3. v1'den korunanlar

Doğru kararlardı, aynen kalıyor:

- **Durum modeli ayrımı:** `completed / partial / failed / canceled / not-run`. "Tamamlandı" kodun hatasız olduğu anlamına gelmez.
- **Kısmi analiz eski bulguyu "çözüldü" saymaz.** Baseline'ın en değerli kuralı.
- **Eksik motor 0 bulguya çevrilmez.** Sessiz yeşil yasak.
- **Baseline kimliği sürümlenir; belirsiz eşleşme "aynı bulgu" sayılmaz.** Satır ekleme, dosya taşıma, aynı fonksiyonda iki aynı uyarı senaryoları test edilir; rename kesin değilse bulgu yeni gösterilir.
- **İptalde/timeout'ta tek tam JSON belgesi**, elde kalan bulgularla.
- **Konumsuz bulgu sahte satıra bağlanmaz.** Depo kökü dışındaki yol açıkça işaretlenir.
- **Sayısal güven skoru yok**; önem, güven ve tamlık ayrı boyutlar. Motorun severity'si bizim iddiamızdan güçlü gösterilmez.
- **Deduplication:** aynı motorun aynı kimlikteki tekrarı birleşebilir; farklı motorların benzer mesajı otomatik aynı hata sayılmaz. Korelasyon nedensellik diye etiketlenmez.
- **Diff farkındalığı iki ayrı iştir:** (1) tam analizden yalnız yeni bulguyu göstermek, (2) analiz edilecek paket kümesini daraltmak. Önce (1); (2) etki haritası eksikse geniş analize döner. Mevcut `hunt --changed` değişmez.
- **Ölçüm olmadan performans iddiası ve yüzde hedefi yok.**
- **Fork yalnız somut engel + benchmark + upstream seçeneği kanıtıyla.**
- **Sıfır bulgu ≠ doğrulama.** "0 yanlış pozitif" boş örneklemde ölçüm değildir.
- **İlk kapsam küçük tutulur** (v1: Aşama 0–2; v2: A0–A1).

---

## 4. Doğrulanmış proje durumu

v1'in bu bölümü soyuttu ("policy değişmez", "TUI toptan yazılmaz"). Aşağısı dosya ve satırla doğrulanmış durum; planın dayandığı zemin bu.

### 4.1. Ölçek

| Ölçü | Değer |
|---|---|
| Go satırı (test dahil) | 22.598 |
| Test dosyası | 90 |
| Test fonksiyonu | 308 `Test*` + 2 `Fuzz*` (internal + cmd), 90 test dosyası |
| Modül | `go 1.26`, **sıfır `require`** (`go.mod`) |
| Komut yüzeyi | 8 komut (`internal/cli/cli.go:203-214`) |
| Kurulu lint motoru | golangci-lint 2.15.0, config dosyası yok (`Makefile:33`) |

### 4.2. Sözleşme dosyaları ve gerçek davranışları

| Dosya | Bugünkü gerçek | v2 kuralı |
|---|---|---|
| `internal/domain/errors.go:9-73` | 10 exit code + tek çeviri noktası `ExitCode()` | Yeni komutlar **sentetik hata döndürür, kod yazmaz**. Tek ekleme: `ErrFindingsFound` → 8. |
| `internal/domain/errors.go:28,36` | `ErrFlakeFound` = 1, `--fail-on-flake` kapısı | Anlamı flake'e özgü kalır; lint kapısı bu sentinel'i kullanmaz. |
| `internal/domain/capsule.go:15` | `SchemaVersion = "go-flake-hunter/v2"` + `LegacySchema` okuma | Capsule şeması **breaking** değişmez. Race bulgusu opsiyonel alan olarak eklenir; eski capsule'lar okunur (invariant 3, `docs/source-of-truth.md:35`). |
| `internal/domain/capsule.go:27-38` | `confirmed / suspected / partial / probabilistic` | Yeni analiz durumları bu kelime dağarcığıyla çelişmez; `partial` iki yerde aynı anlamda kullanılır. |
| `internal/gotest/runner.go:21-33` | `Runner` arayüzü: `Discover` + `Run` | Arayüz **genişletilmez**. Genel analiz runner'ı yazılmaz. |
| `internal/gotest/runner.go:125-168` | stderr tamponlanıyor ama yalnız `tail` / `BuildOutput` için tutuluyor | Race raporu bugün **kayboluyor**. A1'in tek gerçek kodu burada: `-race` çalıştığında rapor sınırlı biçimde saklanır. |
| `internal/gotest/command_unix.go:11-20`, `command.go:8-14` | `Setpgid` + grup SIGKILL, `WaitDelay = 1s` | `internal/childproc/`'a çıkarılır; adaptörler buradan geçer. |
| `internal/policy/budget.go:39-58` | `MaxRuns` + `MaxWall` (`DefaultMaxWall = 5m`) | Dokunulmaz. Analiz bütçesi `context.WithTimeout` ile. |
| `internal/report/json.go:13-58` | `RunReport{Schema, Flakes, Runs, MaxRuns, Packages}`; tek belge, boş dizi `[]` | Yeni analiz belgesi ayrı schema; **aynı disiplin**: tek belge, her zaman dizi, log stderr'de. |
| `internal/report/sarif.go:126` | rule id `go-flake-hunter/<kind>`, ayrıca `go-flake-hunter/inconclusive` | Yeni bulgular namespace alır (`golangci/<linter>`, `race/data-race`); mevcut id'ler yeniden kullanılmaz. |
| `internal/cli/hunt.go:56-57` | `--format text\|json\|markdown\|sarif`, `--sarif <path>` | Yeni modül bu yazıcılara **adapte edilir**; yeni SARIF/JSON alt sistemi yazılmaz. |
| `internal/cli/cli.go:203-214` | Komutlar `commands()` listesinde; `Run` nil ise "not implemented (task N)" | Yeni komut = bir tablo satırı + bir dosya. |
| `internal/cli/tui_tasks.go:173,207` | TUI, CLI'yi alt süreç gibi çağırıyor: `execute(ctx, []string{"hunt", "--format","json",...}, IO)` | TUI'ye iş mantığı yazılmaz; yeni komut aynı yoldan çağrılır. |
| `internal/cli/doctor.go:17-21` | `doctorCheck{name,status,detail}` ayrı JSON şeması | Sessizce değiştirilmez; motor kontrolü ayrı alan olarak eklenir. |
| `docs/source-of-truth.md:33-34` | "`go test` yalnız `internal/gotest` içinde; başka yerde `exec.Command("go",...)` bug'dır" | Aynı PR'da revize: "dış süreçler yalnız `internal/childproc` üzerinden". |
| `docs/ARCHITECTURE.md:28` | K1 zero external dependencies (stdlib, MVP) | §2/10'daki gibi revize: çekirdek stdlib; motorlar isteğe bağlı executable. |

### 4.3. Bozulma riski taşıyan üç invariant

1. **Exit code tablosu** — immutable, yalnız eklenebilir (`docs/source-of-truth.md:35`).
2. **Tek exec noktası** — çıkarım yapılmadan ikinci bir süreç katmanı invariant'ı fiilen bozar.
3. **Capsule şeması** — breaking değişim `SchemaVersion` bump'ı ister; eski capsule'lar okunmalı.

### 4.4. Mevcut komut yüzeyi

`tui`, `hunt`, `repro`, `compile`, `replay`, `explain`, `init`, `doctor`. Yeni `lint` bunlara **eklenir**; hiçbirinin flag'i, çıktısı veya exit code'u değişmez.

---

## 5. Ürün kapsamı

### 5.1. Değer

- Tek çalıştırmada birden fazla motorun bulgusunu kaynak ve güven kanıtıyla göstermek.
- Analizin tamamlanıp tamamlanmadığını bulgu sayısından bağımsız göstermek.
- Dinamik bulguyu minimize edilmiş witness'a ve (varsa) capsule'a bağlamak.
- Yeni bulguyu teknik borçtan ayırmak.
- Aynı girdiyle aynı çıktıyı tekrar üretmek.

### 5.2. Başlangıçta yapılmayacaklar

- Genel plugin sistemi, dinamik Go plugin, RPC, daemon, distributed scheduler.
- Ortak SSA/AST veritabanı; haricî süreçlerin belleği paylaşılamaz.
- Bulgu mesajından otomatik kök neden veya güven puanı.
- Her statik uyarı için reproducer iddiası.
- Otomatik kod silme, dependency güncelleme, geniş refactor.
- AI, hesap, sunucu, zorunlu bulut.
- Ölçümsüz performans üstünlüğü veya teslim tarihi.

---

## 6. Kararlar

| ID | Karar | Alternatif | Gerekçe | Durum |
|---|---|---|---|---|
| D1 | İlk teslim race kanıtı | Lint köprüsü | Yarısı mevcut; motor çıktısını tekrar basmaktan farklı bilgi üretir | Öneri |
| D2 | Lint motoru = golangci-lint, **config verilmeden** çağrılır | Kendi config'i | `make lint` ile aynı kural seti; iki config = sessiz sapma | Öneri |
| D3 | Baseline ilk sürümde golangci `--new-from-rev` | Kendi baseline şeması | Hazır ve kurulu; kendi şeması için ölçülmüş ihtiyaç yok | A2 sonrası ölçüm |
| D4 | Bulgu kapısı exit **8**, varsayılan kapalı | 1'i paylaşmak | 1 = flake; karıştırma CI'da yanlış alarm | Öneri |
| D5 | Süreç katmanı `internal/childproc`'a çıkarılır | Kopyalamak | Tek iptal semantiği; mevcut regression testleri taşınabilir | Öneri |
| D6 | gosec ayrı motor değil, aynı lint motorunda açık bayrak (`--enable gosec`) | Ayrı binary + adaptör | Analizör kurulu binary içinde; ikinci motor ikinci iptal/parse yüzeyi ve ikinci sürüm takibi demek | Öneri |
| D7 | K1 revize: çekirdek stdlib, motorlar isteğe bağlı executable | "Sıfır bağımlılık" demeye devam | Yanlış iddia dokümanda kalamaz | Öneri |
| D8 | `x/tools` bağımlılığı ancak kendi kuralımız gerekince | Şimdi eklemek | `go.sum` büyür, SLSA hikâyesi zayıflar | Kapı |
| D9 | Motor binary'si pakete gömülmez | Gömülü dağıtım | Lisans + platform + sürüm yükü; kullanıcı kurulumuyla başla | Ölçüm |
| D10 | Fork yalnız somut engel + benchmark + upstream seçeneği ile | Erken fork | Bakım sahibi belirsizliği | Kapı |
| D11 | Autofix ilk sürümde yok | `--fix` | Önkoşul/izolasyon/rollback maliyeti kazancın üstünde | Kapı |

---

## 7. Veri sözleşmesi

### 7.1. `AnalysisRun`

- `schema` (ör. `go-flake-hunter/analysis/v1`), `id`
- motor adı/sürüm, etkin kural kapsamı
- hedefler, build tag'ler, `GOOS/GOARCH`, hedef Go sürümü
- config yolu ve içerik hash'i (**gövde saklanmaz**, secret içerebilir)
- başlangıç/bitiş, süre, motor exit code
- `status` + `statusReason`
- bulgular, kapsanmayan hedefler
- yeniden çalıştırma için executable + argv (ortam değişkenleri filtrelenir)

Mutlak kullanıcı yolları ve tüm ortam değişkenleri varsayılan rapora girmez.

### 7.2. Durumlar

| Durum | Anlam |
|---|---|
| `completed` | Seçilen motor, seçilen kurallar ve bildirilen kapsam tamamlandı. |
| `partial` | Güvenilir çıktı var; seçilen kapsam tamamlanmadı. |
| `failed` | Motor/config/build/parse hatası. |
| `canceled` | Kullanıcı veya üst işlem iptal etti; eldeki bulgular korunur. |
| `not-run` | Motor yürütülmedi (executable yok, kapsam dışı). |

Çok motorlu raporda her durum ayrı saklanır. `completed` ≠ hatasız kod.

### 7.3. `Finding`

- `engine`, `rawRuleID`, `ruleID` (namespaced: `golangci/gosec`, `race/data-race`)
- mesaj, birincil konum, ilişkili konumlar, varsa sembol/paket
- motorun ham severity'si + bizim eşleme tablosundan çıkan severity
- kanıt türü: `static` | `dynamic-observed` | `reproduced`
- doğrulama: `untried` | `reproduced` | `not-reproduced` | `inconclusive`
- bulgunun bildirildiği kapsam/build koşulları
- varsa `capsuleID`
- varsa önerilen düzeltme (**uygulanmadı**)

Sayısal güven skoru yok. Severity eşlemesi motor başına tek tabloda, kod içinde sabit.

### 7.4. Çıktı ve baseline ilişkisi

- JSON stdout'ta tek belge; ilerleme/log stderr'de.
- İptal/timeout'ta da tamamlanmış tek belge; kısmi bulgular içeride.
- SARIF'te motor ve namespaced rule ID korunur; çok motorlu raporda `driver` + `extensions` deseni prototipte tüketiciyle doğrulanır.
- Konumsuz bulgu sahte satıra bağlanmaz.
- **Karar kapısı (D3):** `golangci-lint --new-from-rev/--new-from-patch` + `--output.sarif.path` kombinasyonu ölçülen ihtiyacın tamamını karşılıyorsa kendi baseline'ımız **yazılmaz**; CI reçetesi dokümante edilir. Karşılamıyorsa eksik olan tek davranış (ör. motorlar arası tek baseline) ayrı PR olur.
- Baseline dosyası yazımı açık işlemdir; yarım analiz mevcut kayıtları silmez.
- Suppression açıklaması ilk teslime girmez.

---

## 8. Aşamalar

Her aşama: Yapılacaklar / Kabul kriteri / Dokunulacak dosyalar / Boyut (tahmin, test dahil).

### A0 — Karar kaydı

**Yapılacaklar:** D1–D7'yi onayla; komut adı (`lint`), 8 numaralı kod, K1 revizyon metni. Kod yok.
**Kabul kriteri:** Her açık kararın sahibi ve hangi kanıtla kapanacağı yazılı.
**Dosyalar:** `docs/toolkit/decisions.md`, `docs/source-of-truth.md` (invariant 2), `docs/ARCHITECTURE.md:28` (K1).
**Boyut:** 1 doküman PR'ı.

### A1 — Race kanıtı → yapılandırılmış bulgu

**Neden ilk:** `-race` zaten çalışıyor (`internal/probe/race.go:30`), ama rapor metni atılıyor (`internal/gotest/runner.go:160-168`). Sonuç: kullanıcı "race doğrulandı" görüyor, **hangi iki erişimin çakıştığını** görmüyor. Bu, hiçbir aracın birleştirmediği bilgi.

**Yapılacaklar:**
1. `-race` çalıştığında stderr'den `WARNING: DATA RACE` bloğu sınırlı boyutta saklanır (yeni opsiyonel alan; race kapalıyken boş, maliyet sıfır).
2. Blok ayrıştırılır: iki erişim, goroutine başlangıçları, dosya:satır. Ayrıştırılamayan blok **ham metin olarak** korunur, sessizce düşmez.
3. Bulgu `Finding` modeline dönüşür, capsule'a opsiyonel alan olarak bağlanır.
4. `explain` ve `--format json|markdown|sarif` çıktılarına yansır. Mevcut alanlar değişmez.

**Kabul kriteri:**
- Race fixture'ında iki erişim konumu da JSON'da görünüyor; doğrudan `go test -race` çıktısındaki satırlarla aynı.
- Race bulunmayan witness'ta yeni alan yok, çıktı bayt-aynı.
- Eski capsule fixture'ları okunmaya devam ediyor (şema testi).
- Ayrıştırılamayan blob: çalıştırma `failed` değil; bulgu ham kanıtla raporlanır ve bu durum test edilir.
- `make test` + `make lint` yeşil.

**Dosyalar:** `internal/domain/run.go`, `internal/gotest/runner.go`, `internal/probe/race.go`, `internal/domain/capsule.go`, `internal/report/{text,json,markdown,sarif}.go`, `testdata/fixtures/*race*`.
**Boyut:** ~300–400 satır, 1–2 PR.

### A2 — Lint köprüsü (tek komut)

**Yapılacaklar:**
1. `internal/childproc`: `command_unix.go` + `command_windows.go` + `command.go`'daki platform/iptal davranışı çıkarılır; `gotest` onu çağırır. Davranış değişmez, mevcut iptal testleri taşınır.
2. `internal/golangci`: sürüm tespiti, argv, JSON ayrıştırma, exit code yorumu, stderr kuyruğu. Ağ yok, `go install` yok.
3. `internal/analysis`: `AnalysisRun` + `Finding` + normalize. İlk etapta tek motor; genel `Engine` arayüzü **yok**.
4. `internal/cli/lint.go`: `lint [packages] --format text|json|markdown|sarif`, `--timeout`, `--fail-on` (varsayılan kapalı), `--enable <linter>` (motora aynen geçer), `--config` yalnız açıkça verilirse.
5. TUI: `commands()` üzerinden aynı komut; ayrı mantık yok.

**Kabul kriteri:**
- Aynı hedef/motor/config için doğrudan `golangci-lint` ile `lint` aynı **maddi** bulgu kümesini veriyor (golden test, sürüm sabit).
- Motor yoksa: exit 2 + "gerekli motor bulunamadı", **0 bulgu değil**.
- Motor crash/timeout: `failed`, exit 10 / 4; elde bulgu varsa raporda korunur.
- stdout tek JSON belgesi; `--progress` stderr'de.
- Mevcut 8 komutun çıktısı ve exit code'ları değişmemiş (regression testi).
- `--fail-on` verilmezse bulgu varken exit 0; verilirse exit **8**.
- `internal/cli` → `internal/analysis`; ters yön yok.

**Dosyalar:** `internal/childproc/*` (yeni), `internal/gotest/command*.go` (ince), `internal/golangci/*` (yeni), `internal/analysis/*` (yeni), `internal/cli/lint.go` (yeni), `internal/cli/cli.go` (tek satır), `internal/report/*` (adaptör), `testdata/tool-output/golangci-2.15.0.json`.
**Boyut:** ~700–900 satır, 3–4 PR.

### A3 — Baseline/gate kararı (kod olmayabilir)

**Yapılacaklar:** Gerçek repoda üç senaryo ölçülür: satır ekleme, dosya taşıma, aynı fonksiyonda iki aynı uyarı. golangci'nin `--new-from-*` çıktısı yeterli mi?
**Kabul kriteri:** Yeterliyse `docs/toolkit/baseline.md`'de CI reçetesi + ölçüm tablosu, kod yok. Değilse eksik davranış tek PR olarak tanımlanır.
**Boyut:** 0 veya 1 küçük PR.

### A4 — Dağıtım ve offline

**Yapılacaklar:** `doctor`'a motor kontrolü (ayrı alan); sürüm aralığı dokümanı; üç platform matrisi; ağ kapalı deneme; lisans envanteri. Normal analiz komutu araç indirmez.
**Kabul kriteri:** Önceden hazırlanmış girdilerle ağ kapalı analiz çalışıyor; eksik girdi açık hata; analiz sırasında örtük indirme yok.
**Dosyalar:** `internal/cli/doctor.go`, `docs/toolkit/engines.md`, `.github/workflows/ci.yml`.
**Boyut:** ~200 satır + doküman.

### A5 — İkinci motor (yalnız gerçek talep)

Aday: `actionlint`. A2'nin iki gerçek akışı görüldükten sonra ortak adaptör sözleşmesi çıkarılır; o zamana kadar `internal/golangci` somut kalır.
**Kabul kriteri:** CLI ve TUI aynı istek için aynı bulguları ve durumları üretiyor; iki motorun durumu raporda ayrı.
**Boyut:** ~400 satır.

### A6 — Ertelenen modüller (talep + ölçüm kapısı)

`goleak`, `benchstat`, `govulncheck`, `deadcode`, `go mod graph`, mimari kurallar, kontrollü düzeltme. Her biri ayrı PR; ortak kural: hazır çıktıyı tekrar basmıyorsa ve günlük akışa değer katıyorsa. gosec bu listede yok: ayrı motor değil, mevcut lint motorunda bir bayrak (D6).

---

## 9. Süreç kuralları

1. Motorun gerçek yolunu ve sürümünü bul; desteklenmiyorsa açık hata.
2. Shell yok: executable + argv.
3. stdout, motorun **gerçek** formatına göre ayrıştırılır; NDJSON varsayılmaz. Token sınırı motor başına belgelenir, keyfî ortak değer atanmaz.
4. stderr sınırlı ve filtrelenmiş kuyruk; secret maskeleme adaptör sınırında.
5. Exit code adaptörde yorumlanır; ham kod raporda ayrıca saklanır.
6. İptalde süreç grubu temizlenir (`childproc`), parser ve goroutine'ler kapanır.
7. Ayrıştırılabilen bulgular durumla birlikte döner.
8. Ağır motorlar başlangıçta **sırayla**; motorun kendi paralelliğiyle iç içe yük çıkarılmaz.

Bütçenin dürüst sınırı: `--timeout` ve paralel motor sayısı motorun RAM'ini sınırlamaz; OOM koruması raporlanmaz.

---

## 10. Motor matrisi

| Modül | Motor | Durum | Not |
|---|---|---|---|
| Flake tarama/kanıt | **kendi** (`probe`, `search`) | Var | Projenin farkı. |
| Race kanıtı | **kendi** + `-race` | A1 ile tamamlanır | Konum çıkarımı yeni. |
| Lint | golangci-lint 2.15.0 | A2 | Config'siz, `make lint` ile aynı. |
| CI workflow | actionlint | A5, talep varsa | — |
| Güvenlik | gosec (golangci binary'si içinde) | Varsayılan **kapalı**; `--enable gosec` ile açılır | Ayrı binary yok; A1–A5 kapsamında değil. |
| Bilinen açıklar | govulncheck | `make vuln` zaten var | Ayrı modül gerekmez. |
| Geri kalanı | — | Talep gelene kadar yok | deadcode, arch, secrets, benchstat |

---

## 11. PR dizisi

| PR | İçerik | Bağımlılık |
|---|---|---|
| P0 | Kararlar + invariant revizyonları (K1, exec) | Onay |
| P1 | `childproc` çıkarımı (davranış aynı, testler taşınır) | P0 |
| P2 | Race raporu yakalama + parser + testler | P0 |
| P3 | Race bulgusu → `Finding` + capsule alanı + renderer'lar | P2 |
| P4 | `internal/analysis` modeli + `internal/golangci` adaptörü | P1, P3 |
| P5 | `lint` komutu + TUI + golden fixture | P4 |
| P6 | Baseline ölçümü + CI reçetesi (kod olmayabilir) | P5 |
| P7 | `doctor` motor kontrolü + offline matrisi | P5 |

P4 tek başına framework PR'ına dönüşürse P5 ile birleştirilir. Çalışan kullanıcı akışı olmadan altyapı büyütülmez.

---

## 12. Test ve doğrulama

| Katman | Kontrol |
|---|---|
| Parser | Gerçek sürüm çıktısı, konumsuz bulgu, Unicode, Windows yolu, truncated/bozuk çıktı, çoklu `DATA RACE` bloğu |
| Süreç | Yardımcı test süreciyle stdout/stderr yükü, crash, iptal, torun süreç temizliği |
| Uygulama | Fake adaptörle durum/öncelik, kısmi sonuç koruma, bütçe |
| Rapor | Tek JSON belge, boş diziler, SARIF şeması, kaynak/rule korunması, kararlı sıralama |
| Baseline | Satır ekleme, aynı kuralın iki konumu, config/build kapsamı değişimi, kısmi tarama |
| Geriye uyum | Eski capsule fixture'ları; 8 mevcut komutun exit code ve çıktısı |
| Secret | Canary değerin stdout/stderr/JSON/SARIF/cache/fixture'da bulunmaması |
| CLI/TUI | Aynı istek → aynı sonuç; non-TTY'de TUI açılmaz |
| Platform | darwin/linux/windows süreç ve yol testleri |
| Offline | Ağ kapalı, cache/toolchain hazır ve eksik senaryolar |

Golden testler uzun kullanıcı metinlerini kilitlemez. Fuzz yalnız gerçekten bozuk giriş yüzeyi varsa (race bloğu ve golangci JSON için uygun).

---

## 13. Ölçüm protokolü

- Sabit üç repo/commit: küçük, orta (bu repo), büyük.
- Doğrudan motor ile `lint` aynı executable/config/hedefle karşılaştırılır.
- Soğuk/sıcak cache ayrı; tekrar sayısı ve ortam kaydedilir.
- Kaydedilen: wall time, peak RSS, çıktı boyutu, bulgu eşitliği, iptal temizleme süresi.
- **Overhead** (bizim katman) motor süresinden ayrılır.
- Eşikler ilk ölçümden sonra; şimdi yüzde hedefi yok.
- Hızlı profilin daha az kural çalıştırması "optimizasyon" sayılmaz.
- Result cache yalnız ihtiyaç ölçülürse; yalnız commit hash'ine güvenilmez.

---

## 14. Riskler

| Risk | Etki | Azaltma |
|---|---|---|
| Eşzamanlı çalışma | PR'lar yanlış tabana oturur, iş karışır | Plan yazılırken ağaç değişti: HEAD `008b320` → `89de9c5` ilerledi, untracked dosyalar temizlendi. Her PR öncesi `git log -1` + `git status` doğrula; PR tek konu, tek taban |
| `childproc` çıkarımı iptal davranışını bozar | Torun süreç sızar | Çıkarma mekanik; `cancel_unix_test.go` ve CI'daki cancellation işi taşınmadan silinmez |
| Race parser Go sürümüyle değişir | Bulgu kaybı | Ayrıştırılamayan blok ham metinle korunur; fixture sürüme sabitlenir |
| golangci JSON şeması sürümle değişir | Adaptör kırılır | Desteklenen sürüm aralığı yazılı; bilinmeyen sürüm açık hata, sessiz boş sonuç değil |
| Exit 8'i tüketiciler bilmiyor | CI yanlış yorumlar | `--fail-on` varsayılan kapalı; kod dokümante ve `help` çıktısında |
| Kapsam yeniden büyür | Yine platform planı | A6 kapısı: ölçülmüş talep yoksa modül yok |

---

## 15. Açık sorular

1. Race bulgusu capsule'a mı, ayrı analiz belgesine mi yazılsın? (Öneri: capsule'a opsiyonel alan; `explain` tek dosyadan çalışsın.)
2. Komut adı `lint` mi kalsın, `check` mi olsun?
3. Exit 8 onaylanıyor mu, yoksa kapı hiç kodlanmasın mı (yalnız raporlama)?
4. ~~Desteklenen minimum Go sürümü: modül `go 1.24` diyor, CI 1.27 ile test ediyor; motorların minimumu ayrıca doğrulanmalı.~~
   **Kapandı (2026-11-25):** build tabanı `go 1.26` (CI matrisi 1.26 + 1.27); *hedef repo* tabanı
   `doctor` içinde 1.24 olarak kalıyor — build tabanıyla karıştırılmamalı.
5. Race parser kapsamı: yalnız `DATA RACE` bloğu mu, `Read at` / `Previous write at` / goroutine başlangıçları mı?
6. Motor sürümü nasıl sabitlenir: `doctor` uyarısı mı, zorunlu aralık mı?

---

## 16. Kaynaklar

1. [golangci-lint mimarisi](https://golangci-lint.run/docs/contributing/architecture/) — ortak yürütme, cache, paralellik; ikinci bir lint runner'ı yazmama gerekçesi.
2. [golangci-lint CLI](https://golangci-lint.run/docs/configuration/cli/) — `--new-from-*`, `--output.*`, cache ve config yüzeyi.
3. [golangci-lint module plugins](https://golangci-lint.run/docs/plugins/module-plugins/) — özel kural için mevcut genişletme seçeneği; başlangıç şartı değil.
4. [Staticcheck formatters](https://staticcheck.dev/docs/running-staticcheck/cli/formatters/) — JSON akışı ve severity anlamı.
5. [Go analysis API](https://pkg.go.dev/golang.org/x/tools/go/analysis) — Diagnostic, SuggestedFix.
6. [Go packages API](https://pkg.go.dev/golang.org/x/tools/go/packages) — build koşullu paket yükleme.
7. [actionlint](https://github.com/rhysd/actionlint) — CLI/Go API ve workflow analizi.
8. [goleak](https://github.com/uber-go/goleak) — test entegrasyonu ve paralel test sınırları.
9. [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) — tekrarlı benchmark karşılaştırması.
10. [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) — açık analizi ve komut sözleşmesi.
11. [Go vulnerability management](https://go.dev/doc/security/vuln/) — açık verisi ve Go güvenlik araçları.
12. [Go deadcode](https://go.dev/blog/deadcode) — erişilebilirlik analizi ve sınırları.
13. [gosec](https://github.com/securego/gosec) — Go güvenlik kuralları (golangci profili içinde).
14. [Gitleaks](https://github.com/gitleaks/gitleaks) — secret tarama ve bakım durumu.
15. [go-arch-lint](https://github.com/fe3dback/go-arch-lint) — import tabanlı mimari kurallar.

Belge tarihindeki inceleme, uygulama tarihindeki sürüm/API/lisans kontrolünün yerini tutmaz.
