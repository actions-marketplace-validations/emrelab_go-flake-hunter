# Go Flake Hunter — Master Roadmap & Professional Audit Checklist

**Tarih:** 7 Aralık 2026  
**Başlangıç referansı:** v0.5.2; `main` üzerinde önceki sohbetlerde incelenen dosyalar  
**Depo:** https://github.com/emrelab/go-flake-hunter  
**Kontrol listesi:** 292 madde (22 gözlemlenmiş mevcut yetenek, 270 açık denetim/geliştirme/karar maddesi).  
**Amaç:** Önceki GHCR, terminal kurulumu, Homebrew ve iki profesyonel denetimdeki önerileri tek, takip edilebilir geliştirme ve doğrulama planında birleştirmek.

> Bu belge bir uygulama planıdır; burada sıralanan yeni özellikler henüz gerçekleştirilmiş sayılmaz. İnceleme GitHub üzerinden okunan belirli kaynaklar, workflow'lar ve belgelerle sınırlıdır. Yeni test çalıştırılmadı, depo ayarlarının tamamı görülmedi, tüm kod satır satır denetlenmedi. v0.5.2 etiketi ile `main` aynı commit olmayabilir; uygulamadan önce referanslar sabitlenmelidir. Önceki öneriler birleştirilmiş, benzer görevler tekilleştirilmiş, kabul koşulları eklenmiştir.

## 0. Kullanım ve iş takip sistemi

GitHub veya bir Markdown editöründe `- [ ]` kutularını tamamlanan görevler için `- [x]` yap. Bir maddeyi yalnızca kabul koşulu karşılandığında işaretle. Bir özelliğin varlığı ile doğru çalıştığının ispatı ayrı şeylerdir.

| Öncelik | Anlamı |
|---|---|
| P0 | Doğruluk, güvenlik, veri bütünlüğü veya yayın engelleyici risk |
| P1 | Profesyonel dağıtım, sürdürülebilirlik ve güvenilirlik için önemli |
| P2 | Ürün kalitesini, kullanıcı deneyimini ve benimsenmeyi artırır |
| P3 | Talep ve kapasite oluşunca değerlendirilecek; zorunlu değil |

Durumlar: **MEVCUT** (dosya veya belgeyle gözlemlendi), **KISMİ** (kapsam tamamlanmalı), **ADAY** (öneri, eksikliği kesinleşmedi), **DOĞRULANMALI** (kanıt yetersiz), **RİSK** (somut inceleme hedefi, doğrulanmış açık olmayabilir), **ERTELENDİ** (şimdilik uygulanmayacak). Tamamlandı kutusu ayrı bir karardır. P0 etiketi tek başına doğrulanmış güvenlik açığı anlamına gelmez.

### 0.1 Başlangıç ve çalışma kuralları

- [ ] **AUD-01 | P0 | DOĞRULANMALI — Referansı sabitle.** `main` SHA, son release tag'i, Go sürümü, platform ve temiz/dirty çalışma ağacını kaydet; tag ile main farkını belirle.
- [ ] **AUD-02 | P0 | DOĞRULANMALI — Tam envanter çıkar.** Tüm dosyalar, workflow'lar, release asset'leri, GitHub ayarları, CLI komutları/flag'leri, şemalar, testler ve açık issue'ları listele.
- [ ] **AUD-03 | P0 | DOĞRULANMALI — Her görevi kanıtla eşleştir.** `MEVCUT / EKSİK / KISMİ / DOĞRULANMALI / GEREKSİZ` sınıflandırmasını gerçek kaynak ve test kanıtıyla güncelle; gereksiz yeniden geliştirme yapma.
- [ ] **AUD-04 | P0 | DOĞRULANMALI — Baseline doğrulaması.** Format, vet, lint, test, race, fixture, build, smoke, docs drift, fuzz ve coverage sonuçlarını; süre, commit ve hata loglarıyla kaydet.
- [ ] **AUD-05 | P1 | ADAY — İş yönetimi.** Görev ID'lerini GitHub Issues/Milestones/Projects ile eşleştir; sorumlu, bağımlılık, kabul kriteri, PR ve kanıt bağlantısı ekle.
- [ ] **AUD-06 | P1 | ADAY — Değişiklik stratejisi.** Küçük PR'lar, bir değişiklik bir amaç, regresyon testleri, geri alma planı, release notları; mevcut sıfır harici Go modülü bağımlılığı ilkesini koru veya gerekçeli ADR ile değiştir.
- [ ] **AUD-07 | P1 | ADAY — Kanıt standardı.** Her tamamlanan görevin test çıktısı, platform, SHA, araç sürümü ve ilgili dokümanını kaydet; ölçülmemiş iddialarda bulunma.

### 0.2 Görev kanıt şablonu

```text
Görev ID:
Öncelik:
Başlangıç durumu:
Nihai karar: MEVCUT / TAMAMLANDI / KISMİ / ERTELENDİ / GEREKSİZ
İlgili commit / PR:
Kabul testi ve komutu:
Test ortamı / sürümler:
Sonuç ve log bağlantısı:
Kalan sınırlamalar:
```

## 1. Mevcut altyapı — koruma ve yeniden doğrulama listesi

Aşağıdaki işaretli kutular, önceki okumada **varlığı görülen** yeteneklerdir. Üretim kabul testinin başarılı olduğu veya GitHub ayarının etkin olduğu iddiası değildir. Bölüm 0 ve sonraki kabul görevleri ayrıca yürütülmelidir.

- [x] **BASE-01** GitHub Releases; v0.5.2 için changelog ve README kurulum referansı.
- [x] **BASE-02** `go install github.com/emrelab/go-flake-hunter/cmd/go-flake-hunter@v0.5.2`.
- [x] **BASE-03** Linux amd64/arm64, macOS amd64/arm64, Windows amd64 için release derleme matrisi.
- [x] **BASE-04** Release workflow'da SHA256SUMS, SPDX SBOM üretimi, build/SBOM attestations, asset envanteri ve annotated tag kontrolü.
- [x] **BASE-05** GitHub Actions Marketplace entegrasyonu; prebuilt binary, checksum/sürüm kontrolü, kaynak derleme fallback, capsule artifact, job summary ve isteğe bağlı SARIF.
- [x] **BASE-06** GitHub Pages altyapısı (mimari belgede belirtiliyor; canlı site ayrıca doğrulanmalı).
- [x] **BASE-07** Apache-2.0 lisansı; SECURITY.md, CONTRIBUTING.md, CHANGELOG.md.
- [x] **BASE-08** GitHub Actions Dependabot yapılandırması; Go modülünde harici bağımlılık olmaması belgelenmiş.
- [x] **BASE-09** Linux/macOS/Windows CI matrisi, Go 1.26/1.27, gofmt, vet, race, repeat, fixtures, build, lint, govulncheck, coverage.
- [x] **BASE-10** Nightly `-count=10` ve kendi kendini tarama (self-hunt/dogfooding); bazı test-only paketlerin nightly self-hunt dışı olduğu belgelenmiş.
- [x] **BASE-11** Action smoke, TUI smoke, artifact round-trip ve docs drift kontrolü.
- [x] **BASE-12** CLI: hunt, repro, replay, compile, explain, doctor, init, tui, help, version.
- [x] **BASE-13** TUI, native terminal desteği, NO_COLOR (TUI), klavye kullanımı, önizleme/onay, session settings.
- [x] **BASE-14** Repeat, order, parallel, environment hipotezleri; witness küçültme, replay, regression oluşturma.
- [x] **BASE-15** JSON/Markdown/text/SARIF 2.1.0 raporları; exit code sözleşmesi; JSON `go-flake-hunter/v2`, doctor v1.
- [x] **BASE-16** Capsule, baseline v2, commit-bağımsız defect fingerprint, `--changed`, `--base`, `--jobs`, `--fast`, `--race`, bütçe ve timeout kontrolleri.
- [x] **BASE-17** `repro --from-json`, `init --replay-capsule`, `compile --dry-run/--print/--verify`, CLI progress ve stderr ayrımı (belgelenen davranış).
- [x] **BASE-18** Confirmed/suspected/partial ayrımı, broken/skipped/incomplete raporları, Wilson güven aralığı.
- [x] **BASE-19** Kullanıcı dosyalarını koruma, terminal escape temizleme, capsule boyut sınırı, süreç ağacı iptali ve temporary witness temizliği (belgelenen korumalar).
- [x] **BASE-20** Mimari, performans, CI reproduction, TUI ve gerçek dünya doğrulama belgeleri; gerçek GIF demoları.
- [x] **BASE-21** Hedefli gerçek dünya örnekleri: slug, CLIProxyAPI, jamf-cli, Kubernetes, Istio; genel recall/precision iddiası değil.
- [x] **BASE-22** Derleme Go sürümü (1.26+) ve hedef toolchain tabanı (1.24) ayrımı CI'da kısmen doğrulanıyor.

## 2. Somut bulgular ve ilk düzeltmeler

- [ ] **FIX-01 | P1 | RİSK — Marketplace açıklaması.** `action.yml` içindeki 1-minimal iddiasını deterministik witness kapsamıyla sınırlandır; olasılıksal witness için yalnızca aramanın bulduğu en küçük kümeyi söyle. README, changelog ve Marketplace metni eşleşsin.
- [ ] **FIX-02 | P1 | RİSK — CONTRIBUTING CI matrisi.** Belge Go 1.27 için Linux derken incelenen CI üç OS × iki Go sürümü çalıştırıyor. Dokümanı güncelle ve drift testi ekle.
- [ ] **FIX-03 | P1 | RİSK — Toolchain açıklığı.** Kurulum/derleme gereksinimi ile hedef Go testlerini çalıştırma gereksinimini ayır; prebuilt binary Go derlemesini gerektirmez fakat hedef testleri için uyumlu Go gerekir. GOTOOLCHAIN=auto etkisini de anlat.
- [ ] **FIX-04 | P1 | RİSK — Desteklenen sürümler.** SECURITY.md'deki 0.3.x/0.4.x/0.5.x destek sözünün bakım kapasitesine uygunluğunu değerlendir; kapsam ve güvenlik yamalarını netleştir.
- [ ] **FIX-05 | P1 | RİSK — Nightly kapsam iddiası.** 'Full' self-hunt yorumlarıyla test-only paket filtrelerini uzlaştır; repeat-sweep ile self-hunt'un farklı kapsama sahip olduğunu açıkla.
- [ ] **FIX-06 | P1 | RİSK — Action format açıklaması.** `format` input açıklaması text/markdown/json derken SARIF davranışı kodda yer alıyor; geçerli formatları ve `upload-sarif` ilişkisini doğrula ve belgeyi eşleştir.
- [ ] **FIX-07 | P1 | DOĞRULANMALI — CI recipe semantiği.** Exit 3/4 durumlarında partial veya suspected capsule bulunabileceğini, artifact saklama ve summary politikasını mevcut CLI davranışıyla uyumlu hale getir; 'hiç witness yok' gibi aşırı genellemeler yapma.
- [ ] **FIX-08 | P1 | RİSK — v0.5.2 temiz tarama performansı.** Changelog'daki açıklanamayan yavaşlamayı yeniden üret; cold/warm, clean/high-output senaryolarını ayrı ölç ve sonuçları sakla.

## 3. Release ve dağıtım güvenilirliği

- [ ] **REL-01 | P0 | RİSK — Gerçek release binary kabul testi.** Beş native hedefte dağıtılacak binary ile `version`, `doctor`, `hunt`, `replay`, `compile --verify` çalıştır; pozitif, negatif ve incomplete fixture'ları kullan. Önceki release workflow okumasında sürüm kontrolü vardı, bu tam zincir görülmedi.
- [ ] **REL-02 | P0 | ADAY — Release kapısı.** Test, build, inventory, checksum, smoke, SBOM/attestation başarısızsa publish gerçekleşmesin; kısmi release veya hatalı tag davranışını test et.
- [ ] **REL-03 | P0 | ADAY — Post-release doğrulaması.** Gerçek yayımlanmış asset'leri bağımsız ortamda indir; checksum, provenance, sürüm ve çalıştırma sonuçlarını kontrol et.
- [ ] **REL-04 | P1 | ADAY — Temiz kurulum matrisi.** Go install, manuel binary, Homebrew ve eklenecek tüm desteklenen yolları temiz OS/arch ortamlarında dene; install, upgrade, downgrade, uninstall.
- [ ] **REL-05 | P1 | DOĞRULANMALI — Immutable Releases.** GitHub ayarını kontrol et; destekleniyorsa release asset/tag değişmezliğini dene; rollback için eski sürümü koru.
- [ ] **REL-06 | P1 | ADAY — Tekrarlanabilir build.** Sabit kaynak, toolchain, ortam ve flag'lerle bağımsız derlemelerin hash'lerini karşılaştır; platforma özgü farkları belgeleyip doğrulanmamış reproducibility iddiası yapma.
- [ ] **REL-07 | P1 | ADAY — Release manifest.** Sürüm, commit, OS/arch, binary adı, SHA-256, SBOM, provenance, minimum gereksinim ve asset URL alanlarını makine-okunur olarak üret.
- [ ] **REL-08 | P1 | ADAY — Artefact tüketici doğrulaması.** `gh attestation verify` ve SHA256SUMS komutlarını kullanıcıya sun; CI ve installer'da doğrulama başarısızlığının güvenli şekilde ele alınmasını test et.
- [ ] **REL-09 | P1 | ADAY — Release politikası.** SemVer, annotated tag, prerelease/latest ayrımı, geri alma, güvenlik düzeltmesi, yayın sonrası doğrulama ve paket güncelleme sırasını belgeleyip dry run yap.
- [ ] **REL-10 | P2 | ADAY — RC sürümleri.** `vX.Y.Z-rc.N` üretimini test et; kararlı kanalın yanlışlıkla RC kurmadığını doğrula.
- [ ] **REL-11 | P2 | ADAY — Release notes otomasyonu.** Changelog ve tag mesajlarını tutarlı üret/denetle; mevcut mekanizmayı gereksiz değiştirme.
- [ ] **REL-12 | P2 | ADAY — GoReleaser kararı.** Mevcut gelişmiş workflow ile karşılaştır; ancak bakım maliyetini gerçekten düşürürse pilot uygula, sırf araç kullanmak için migration yapma.
- [ ] **REL-13 | P3 | ERTELENDİ — Windows ARM64.** Cross-build ve gerçek native çalışma doğrulaması mümkün olunca destekle; yalnızca derlenmiş olmasını destek garantisi sayma.
- [ ] **REL-14 | P2 | ADAY — Release indirme belgeleri.** Her mimari için doğru dosya, kurulacak binary adı, PATH, executable izinleri ve checksum örnekleri; macOS/Windows platform uyarılarını test et.

## 4. Paket yöneticileri ve tek komutla kurulum

### 4.1 Homebrew (öncelikli)

- [ ] **PKG-01 | P1 | ADAY — Homebrew Tap deposu.** `emrelab/homebrew-tap` oluştur veya varsa doğrula; önceki sorgu 404 döndürdü (yokluğun kesin ispatı değil). CLI için formula yaklaşımını değerlendir.
- [ ] **PKG-02 | P1 | ADAY — Formula.** macOS Intel/Apple Silicon ve desteklenen Linux mimarileri için gerçek release URL ve SHA-256; lisans, açıklama, homepage, test, gerekli Go runtime dokümantasyonu.
- [ ] **PKG-03 | P1 | ADAY — Homebrew otomatik sürüm güncellemesi.** Başarılı release ve doğrulamadan sonra formula PR/güncellemesi; minimum yetki, ayrı depo erişimi, tekrar çalıştırma güvenliği, prerelease filtresi.
- [ ] **PKG-04 | P1 | ADAY — Formula kabul testi.** `brew install emrelab/tap/go-flake-hunter`, `brew upgrade`, `brew uninstall`, `brew test`, `brew audit`; mimariye uygun asset ve version doğrula.
- [ ] **PKG-05 | P1 | ADAY — Homebrew belgeleri.** Kurulum ve kaldırma komutları, tap güveni, Go toolchain gereksinimi, eski sürüme dönme seçenekleri; README ve Pages eşleşsin.
- [ ] **PKG-06 | P3 | ERTELENDİ — Homebrew Core.** Notability ve paket kabul kuralları sağlanırsa resmî formula başvurusu; kabul edilmeden `brew install go-flake-hunter` komutunu tap'siz çalışır diye duyurma.

### 4.2 Shell ve Go ekosistemi

- [ ] **PKG-07 | P1 | ADAY — POSIX installer.** `install.sh`: OS/arch algılama, sabit veya latest sürüm, HTTPS, checksum, root gerektirmeyen hedef dizin, PATH yönlendirmesi.
- [ ] **PKG-08 | P0 | ADAY — Installer güvenliği.** Geçici benzersiz dizin, trap/cleanup, atomik kurulum, mevcut binary'yi koruma, hata halinde rollback, unsupported arch ve bozuk indirmede fail-closed; path/symlink güvenliğini test et.
- [ ] **PKG-09 | P1 | ADAY — Installer kullanıcı kontrolü.** Betiği indirip inceleme ve doğrulama yöntemi; isteğe bağlı tek komut, açık hedef dizin ve sürüm seçimi, idempotent update ve uninstall dokümanı.
- [ ] **PKG-10 | P1 | ADAY — Go install uyumluluğu.** Sabit tag ve `@latest` kurulumları, `GOBIN`/PATH, linker stamp vs module build info, Go 1.26/1.27 ve `GOTOOLCHAIN=auto/local` davranışını test et.
- [ ] **PKG-11 | P1 | ADAY — Go Tool directive.** `go get -tool ...@v0.5.2` ve `go tool go-flake-hunter hunt ./...` yöntemini gerçek projede dene; go.mod değişiklikleri ve minimum Go sürümünü yükseltme etkisini belgeleyip onaylamadan genel öneri yapma.
- [ ] **PKG-12 | P2 | ADAY — Mise.** Mevcut ekosistemin GitHub release/Go backend seçeneklerini doğrula; gerçekten değer katarsa sabit sürümle kurulum örneği sun.
- [ ] **PKG-13 | P1 | ADAY — pkg.go.dev.** Modül ve komut sayfalarının sürüm, lisans, açıklama, doküman ve erişim durumunu doğrula; README bağlantısını koru.

### 4.3 Windows ve alternatif dağıtımlar

- [ ] **PKG-14 | P1 | ADAY — Scoop bucket.** Manifest, hash, version/autoupdate, binary alias ve temiz kurulum/yükseltme/kaldırma testleri; gerektiğinde ayrı bucket deposu.
- [ ] **PKG-15 | P2 | ADAY — PowerShell installer.** Güvenli indirme, checksum, kullanıcı PATH, sürüm seçimi, hata ve rollback; script execution policy'yi zorla düşürme.
- [ ] **PKG-16 | P2 | ADAY — WinGet.** Resmî manifest gereksinimlerini ve taşınabilir CLI desteğini kontrol et; doğrulama ve paket kabul süreci sonrası belgeleri yayınla.
- [ ] **PKG-17 | P3 | ERTELENDİ — Chocolatey.** Kullanıcı talebinde paket güvenliği ve bakım maliyetini incele.
- [ ] **PKG-18 | P3 | ERTELENDİ — AUR.** PKGBUILD, checksum, kaynak/binary stratejisi; talep varsa.
- [ ] **PKG-19 | P3 | ERTELENDİ — DEB/RPM.** Linux distro paketleri, sürüm ve bakım yükü; talep varsa.
- [ ] **PKG-20 | P3 | ERTELENDİ — Nix/Nixpkgs.** Tekrarlanabilir dev ortamı ve paket; talep varsa.
- [ ] **PKG-21 | P3 | ERTELENDİ — Snap/Flatpak/Conda.** CLI kullanımına uygunluğu ve gerçek talebi değerlendirmeden geliştirme.

### 4.4 GHCR / Docker (kullanıcının tercihine göre ertelendi)

GitHub Packages, container ve bazı dil ekosistemi paketlerini dağıtır; Go modülleri için doğrudan bir Go registry değildir. GHCR (`ghcr.io`) GitHub Container Registry'dir; Release binary ile aynı şey değildir. Packages bölümünün boş olması hata değildir. Bu proje hedef Go testlerini yerel ortamda çalıştırdığı için Docker Linux ortamı native macOS/Windows davranışının yerine geçmez.

- [ ] **GHCR-01 | P3 | ERTELENDİ — İhtiyaç kararı.** Docker/GHCR yalnızca kullanıcı/CI talebi ve fayda kanıtı oluşursa; Packages bölümünü doldurmak amaç değil.
- [ ] **GHCR-02 | P3 | ERTELENDİ — Dockerfile.** Minimum güvenli imaj, gerekli Go toolchain, binary, kullanıcı yetkileri ve proje mount, çalışma dizini, bağımlılık/cache erişimi.
- [ ] **GHCR-03 | P3 | ERTELENDİ — Multi-arch.** Linux amd64/arm64, gerçek container testleri ve native sonuçlarla farkların belgelenmesi.
- [ ] **GHCR-04 | P3 | ERTELENDİ — Container güvenliği.** Non-root, imaj boyutu, SBOM, scan, provenance, minimum yetki, digest ve sürüm tag'leri.
- [ ] **GHCR-05 | P3 | ERTELENDİ — GHCR publish.** Release sonrası GitHub Actions ile otomatik yayın, public erişim ve repository bağlantısı, `docker pull/run` smoke test, version/README, rollback.
- [ ] **GHCR-06 | P3 | ERTELENDİ — Docker Hub.** GHCR'dan ayrı dağıtımın gerçek talebini ve tekrar eden bakım yükünü değerlendir.

Önerilen ama henüz çalıştığı doğrulanmamış örnekler:

```bash
brew install emrelab/tap/go-flake-hunter
brew upgrade go-flake-hunter
brew uninstall go-flake-hunter
# Go Tool: önce go.mod etkisini test et.
go get -tool github.com/emrelab/go-flake-hunter/cmd/go-flake-hunter@v0.5.2
go tool go-flake-hunter hunt ./...
# GHCR (yalnızca ileride yayımlanırsa):
docker pull ghcr.io/emrelab/go-flake-hunter:latest
docker run --rm -v "$PWD:/workspace" -w /workspace ghcr.io/emrelab/go-flake-hunter:latest --help
```

## 5. GitHub güvenliği ve yazılım tedarik zinciri

- [ ] **SUP-01 | P1 | ADAY — OpenSSF Scorecard.** Ölç, her kontrolü değerlendir, kanıt ve iyileştirme kaydet; skoru amaç haline getirme. Önceki `scorecard.yml` yolu 404 döndürdü; diğer adları ve ayarları kontrol et.
- [ ] **SUP-02 | P1 | ADAY — OpenSSF OSPS Baseline.** Proje için uygun seviye ve kontrol listesi oluştur; her gereksinime kanıt veya gerekçeli N/A ver.
- [ ] **SUP-03 | P2 | ADAY — OpenSSF Best Practices.** Uygun kontrolleri tamamla, hak edilen badge'i al; gereksiz süreç ekleme.
- [ ] **SUP-04 | P1 | ADAY — SLSA.** Mevcut build provenance ve SBOM'u gereksinimlerle eşleştir; doğrulanmış seviye olmadan sertifika/uygunluk iddiası yapma.
- [ ] **SUP-05 | P1 | ADAY — Sigstore/attestations.** Mevcut GitHub attestation sistemini tüketici tarafında doğrula, gereksiz ikinci imzalama altyapısı kurma.
- [ ] **SUP-06 | P1 | RİSK — Full SHA pinning.** Workflow ve composite Action bağımlılıklarını güvenilir tam commit SHA'lara pinle; okunabilir sürüm yorumları ve Dependabot ile güncellemeyi sürdür.
- [ ] **SUP-07 | P1 | DOĞRULANMALI — CodeQL.** Repository ayarları ve tüm workflow isimlerini incele; uygun Go analizi kur veya etkin olanı doğrula (önceki `codeql.yml` yolu 404).
- [ ] **SUP-08 | P1 | ADAY — actionlint.** Workflow syntax, expression, shell ve matrix hatalarını CI'da denetle.
- [ ] **SUP-09 | P1 | ADAY — zizmor.** GitHub Actions izinleri, injection ve riskli workflow desenlerini incele; bulguları triage et.
- [ ] **SUP-10 | P1 | ADAY — ShellCheck.** Shell script ve installer'ı statik analiz et; gerekçeli suppressions.
- [ ] **SUP-11 | P1 | DOĞRULANMALI — Secret scanning ve push protection.** Depo ayarlarını doğrula; etkinleştirilebiliyorsa aç, secret bulunan durumda revoke/rotate prosedürünü belgele.
- [ ] **SUP-12 | P1 | ADAY — Gitleaks.** Gerekirse history ve değişiklik taraması, güvenli allowlist, mevcut GitHub taramasıyla tekrar etmeyen kapsam.
- [ ] **SUP-13 | P2 | ADAY — OSV-Scanner.** Mevcut govulncheck ile karşılaştır; stdlib/toolchain, build ve diğer ekosistem risklerini kapsaması halinde kullan.
- [ ] **SUP-14 | P1 | DOĞRULANMALI — Branch rulesets.** main için required checks, PR, force-push/deletion koruması; tek geliştiriciye uygulanabilir kurallar, bypass denetimi ve recovery.
- [ ] **SUP-15 | P1 | DOĞRULANMALI — Tag rulesets.** Release tag oluşturma/değiştirme/silme yetkileri; immutable releases ile uyum.
- [ ] **SUP-16 | P1 | DOĞRULANMALI — Token/permissions denetimi.** GITHUB_TOKEN, checkout credentials, cross-repo token, PAT/App, OIDC ve publish yetkileri; varsayılan read-only, write yalnızca gerekli job'da.
- [ ] **SUP-17 | P0 | DOĞRULANMALI — Güvenilmeyen PR.** Fork PR kodu/artefact'ı ile privileged workflow veya secret erişimi kesişmesin; `pull_request_target`, `workflow_run`, expression injection risklerini kontrol et.
- [ ] **SUP-18 | P1 | DOĞRULANMALI — Private vulnerability reporting.** SECURITY.md linkinin ve Security sekmesindeki ayarın gerçek durumunu doğrula; test bildirim süreci.
- [ ] **SUP-19 | P1 | ADAY — Güvenlik müdahale politikası.** Bildirim, triage, yama, advisory/CVE gerektiğinde, rollback, sorumlu ve gerçekçi destek süreleri.
- [ ] **SUP-20 | P1 | ADAY — Dependency ve lisans politikası.** Sıfır harici Go modülü bağımlılığını koru; CI araçları, Action'lar, demo/asset ve üçüncü taraf örneklerinin lisanslarını envantere al; Dependabot/govulncheck sonuçlarını düzenli değerlendir.

## 6. Program güvenliği ve veri bütünlüğü

Bu bölümdeki riskler doğrulanmış açık değildir. Saldırı yüzeyinin güvenli yerel fixture'larla test edilmesi amaçlanır.

- [ ] **SEC-01 | P0 | DOĞRULANMALI — Path traversal.** Capsule, `--pkg`, output, witness ve regression yollarında proje dışına beklenmedik yazım/okumayı test et; açıkça yetkilendirilmiş yollarla farkı belirle.
- [ ] **SEC-02 | P0 | DOĞRULANMALI — Symlink ve TOCTOU.** Link değişimi, junction/reparse point, eşzamanlı dosya değişimi; kullanıcı dosyalarını koru.
- [ ] **SEC-03 | P0 | DOĞRULANMALI — Capsule bütünlüğü.** Sahte, değiştirilmiş, eski, yanlış paket/commit veya uyumsuz schema; fail-closed, kullanıcıya kanıtın sınırını bildir.
- [ ] **SEC-04 | P0 | DOĞRULANMALI — Argüman güvenliği.** `go test` çağrıları, GOFLAGS, env ve user-controlled argümanlar; shell injection, argüman sınırı ve flag ayrımını denetle.
- [ ] **SEC-05 | P0 | DOĞRULANMALI — Secret redaction.** Env değerleri, token, path, log, rapor, capsule, TUI, debug ve CI artifact'larında veri sızıntısını test et. Test çıktısı da hassas veri içerebilir.
- [ ] **SEC-06 | P0 | DOĞRULANMALI — Süreç ağacı ve cancellation.** Unix process group, Windows Job Object, child/grandchild, SIGINT, timeout, inherited pipe, orphan ve terminal mode restoration.
- [ ] **SEC-07 | P0 | DOĞRULANMALI — Eşzamanlı taramalar.** Aynı dizinde birden fazla process, lock, witness adı ve capsule yarışı; bozuk kilit/çökme sonrası toparlanma.
- [ ] **SEC-08 | P1 | DOĞRULANMALI — Bozuk girdiler.** JSON, capsule, baseline, log, schema türleri, eksik/bilinmeyen alanlar, invalid UTF-8, truncate ve parse hataları.
- [ ] **SEC-09 | P1 | DOĞRULANMALI — Resource limits.** Büyük log/JSON, deep nesting, capsule boyut sınırları, yüksek çıktı, bellek/disk tüketimi, timeout ve bounded buffering.
- [ ] **SEC-10 | P1 | DOĞRULANMALI — Terminal injection.** ANSI, OSC, escape/control karakterleri, Markdown/SARIF/summary çıktıları ve TUI bracketed paste; Windows paste sınırlamasını belgelemeyi sürdür.
- [ ] **SEC-11 | P1 | DOĞRULANMALI — I/O hataları.** Disk full, permission denied, kısa/partial write, rename hatası, read-only FS; eski kanıtı koru, exit code doğru olsun.
- [ ] **SEC-12 | P1 | DOĞRULANMALI — Crash recovery.** SIGKILL/power loss simülasyonu, stale witness/temp dosyası ve lock toparlanması; kullanıcı değişikliklerini yanlış temizleme.
- [ ] **SEC-13 | P1 | ADAY — Güvenilmeyen repo uyarısı.** `go test` hedef kodu kendi yetkilerinle çalıştırır; root veya privileged CI uyarısı, ağ ve harici hizmet riskleri. Geçici dizin izolasyonunun güvenlik sandbox'ı olmadığını açıkla.
- [ ] **SEC-14 | P2 | ADAY — İsteğe bağlı izolasyon (`--isolate`).** Geçici checkout/worktree deneyi, dirty/untracked dosya politikası, temizleme, özel bağımlılıklar; izolasyon ve yerel ortam sonuçlarının eşdeğer olmadığını belgeleyip kullanıcıya kontrol ver.
- [ ] **SEC-15 | P1 | ADAY — Tehdit modeli güncellemesi.** Güvenilir/güvenilmeyen girdiler, dosya yazımı, dış test kodu, network, paylaşılabilir capsule ve gizli veriler, CI yetkileri; SECURITY.md'de kapsamı ve sınırları netleştir.

## 7. GitHub Actions ürünü ve CI entegrasyonları

- [ ] **ACT-01 | P0 | RİSK — Çoklu Action çağrısı.** Aynı job'da iki veya daha fazla çağrı, farklı format, budget, repo/çalışma dizini; report/capsule/artifact/summary birbirine karışmasın.
- [ ] **ACT-02 | P0 | RİSK — Rapor/SARIF izolasyonu.** İncelenen kodda `$RUNNER_TEMP/go-flake-hunter-report.*` ve `go-flake-hunter.sarif` ortak yollar; invocation-specific benzersiz dizin, eski çıktı yükleme ve overwrite regresyon testi. Henüz çalıştırılarak kanıtlanmış hata değil.
- [ ] **ACT-03 | P0 | DOĞRULANMALI — Exit code ve failure.** Clean, confirmed, suspected, broken, skipped, budget, cancellation, build/report write failure; job status, outputs ve artifact doğru ve ayrı.
- [ ] **ACT-04 | P0 | DOĞRULANMALI — Prebuilt/fallback.** Yanlış tag, eksik asset, hatalı checksum, yanlış version, gh yok, network hatası; kaynak fallback aynı ref'i kullanmalı, güvenlik ve raporlama politikası açık olmalı.
- [ ] **ACT-05 | P1 | ADAY — Harici consumer repository.** Ayrı test repository veya kontrollü consumer fixture ile gerçek Marketplace release ve commit SHA kullanımı; Linux/macOS/Windows, fork PR, yetki ve artifact davranışı.
- [ ] **ACT-06 | P1 | ADAY — Monorepo working-directory input.** Alt modül, boşluklu path, go.work ve birden fazla action invocation; output path sözleşmesi.
- [ ] **ACT-07 | P1 | ADAY — Action input sözleşmesi.** paths/format/timeout/budget/flags doğrulama; shell splitting ve path boşluklarını test et; yanlış input'a açık hata.
- [ ] **ACT-08 | P1 | ADAY — Ayrıntılı Action outputs.** Mevcut `report`/`flakes` uyumluluğunu koruyarak confirmed, suspected, broken, skipped, incomplete, packages-scanned, tests-executed, budget-used, duration, capsule-directory gibi makine-okunur alanları değerlendir; metriklerin birim ve anlamlarını tanımla.
- [ ] **ACT-09 | P2 | ADAY — Job summary.** Tarama sonucu, kapsama ve bütçe durumu, reproducible evidence, rapor linkleri ve ayrık verdict'ler; başarısızlıkta eski rapor sunulmasın.
- [ ] **ACT-10 | P2 | ADAY — PR yorumları.** İsteğe bağlı, güvenli minimum write yetkisi, tek yorumu güncelleme, fork PR sınırları, injection/sanitization; mevcut read-only summary varsayılan kalsın.
- [ ] **ACT-11 | P2 | ADAY — Reusable workflow.** Sürüm-pinned örnekler, monorepo, baseline gate ve replay gate; composite Action ile tekrar eden mantığı azalt.
- [ ] **ACT-12 | P3 | ERTELENDİ — GitHub Checks API.** Inline annotations ve özel check run; SARIF yeterliyse ek bakım yükü alma.
- [ ] **ACT-13 | P2 | ADAY — GitLab CI.** Install, scan, exit code, artifact ve JUnit örneği; gerçek örnek pipeline ile doğrula.
- [ ] **ACT-14 | P2 | ADAY — Jenkins.** Jenkinsfile, report/artifact, koşullu gate ve toolchain sürümü.
- [ ] **ACT-15 | P2 | ADAY — Azure DevOps.** Pipeline YAML, publish artifact/test result ve gate örnekleri.
- [ ] **ACT-16 | P2 | ADAY — CircleCI.** Config örneği, cache, artifact ve exit davranışı.
- [ ] **ACT-17 | P3 | ERTELENDİ — VS Code eklentisi.** Talep halinde önce CLI/JSON tabanlı prototip; yeni engine yazma.
- [ ] **ACT-18 | P3 | ERTELENDİ — GoLand eklentisi.** IDE entegrasyonu, CLI sürüm uyumu, kullanıcı talebi ve bakım maliyeti.

## 8. CLI, TUI, yapılandırma ve veri sözleşmeleri

- [ ] **CLI-01 | P1 | ADAY — Bash completion.** Komut/flag önerileri, statik shell script ve güvenli completion; gerçek shell testi.
- [ ] **CLI-02 | P1 | ADAY — Zsh completion.** macOS öncelikli, Homebrew formula ile kurulum ve güncelleme testi.
- [ ] **CLI-03 | P2 | ADAY — Fish completion.** Fish sürümleri için test ve dokümantasyon.
- [ ] **CLI-04 | P2 | ADAY — PowerShell completion.** Windows terminal ve Scoop ile kullanım testi.
- [ ] **CLI-05 | P1 | ADAY — Man pages.** `man go-flake-hunter`, alt komutlar, flag, exit code, örnekler; help ile drift denetimi.
- [ ] **CLI-06 | P1 | KISMİ — NO_COLOR ve non-interactive çıktı.** TUI desteği mevcut; CLI, piped/CI, TERM=dumb, stdout/stderr, `--progress off/plain` ve renk kontratını test et.
- [ ] **CLI-07 | P1 | ADAY — Proje config dosyası.** JSON (stdlib) veya gerekçeli TOML; versioned schema, timeout/budget/paths/report/runner, güvenli varsayılanlar, bilinmeyen alan politikası.
- [ ] **CLI-08 | P1 | ADAY — Config precedence.** CLI flags, environment, proje config ve varsayılanlar sırası; env secret'larını config'e yazma; `config validate` ve `config show` etkin ayarları güvenli sunmalı.
- [ ] **CLI-09 | P2 | ADAY — XDG/OS dizinleri.** Config/cache/state için XDG ve Windows/macOS uyumu; proje-local capsule ve baseline davranışını koru, migration stratejisi.
- [ ] **CLI-10 | P1 | ADAY — JSON Schema.** Mevcut report/capsule/baseline/doctor sözleşmelerini kaynakla eşleştir; gerçek sürümlü schema dosyaları yayımla, örnekleri CI'da doğrula; config eklenirse schema ekle.
- [ ] **CLI-11 | P1 | ADAY — Geriye dönük uyumluluk.** Eski capsule, report ve baseline okuyucuları; v1/v2 migration, bilinmeyen sürüm fail-closed, eski fixture'lar; upgrade/downgrade kısıtları.
- [ ] **CLI-12 | P1 | ADAY — CLI contract.** Exit code, flag, help, stdin/stdout/stderr, JSON single document, env precedence, deprecation ve SemVer politikasını testlerle sabitle.
- [ ] **CLI-13 | P2 | ADAY — `doctor --verbose`.** Ayrıntılı ama redacted teşhis; Go PATH/toolchain, yazma izni, Git, race, cache ve platform sınırlamaları; normal doctor'ın test çalıştırmadığını koru.
- [ ] **CLI-14 | P2 | ADAY — `report merge`.** Farklı taramaları kimlik ve şema kontrolüyle birleştir; incomplete/duplicate durumları sakla.
- [ ] **CLI-15 | P2 | ADAY — `report diff`.** Yeni, devam eden, çözülen, gözlenmemiş bulguları fingerprint ile ayır; gözlenmemişi otomatik düzeldi sayma.
- [ ] **CLI-16 | P1 | ADAY — `capsule validate`.** Schema, fingerprint/ID, bütünlük ve replay uyumluluğu; geçerli dosyanın gerçek neden kanıtı olduğunu iddia etme.
- [ ] **CLI-17 | P1 | ADAY — `capsule sanitize`.** Paylaşım öncesi path/test/log/secret temizliği; replay için eksik bilgi oluşursa açıkça işaretle; orijinal dosyayı koru.
- [ ] **CLI-18 | P2 | KISMİ — `--dry-run`.** Compile'da mevcut; diğer yazma/kurulum/init işlemlerinde anlamlı önizleme ve side-effect sözleşmesini değerlendir.
- [ ] **CLI-19 | P2 | ADAY — `--quiet`.** Otomasyon çıktısını azalt; hata ve makine-okunur raporu yanlışlıkla saklama; mevcut progress seçenekleriyle çakışmayı önle.
- [ ] **CLI-20 | P2 | ADAY — JUnit XML.** CI entegrasyonları için şema ve exit semantics; confirmed/suspected/broken/skipped/incomplete ayrımı; clean ve bozuk rapor testleri.
- [ ] **CLI-21 | P2 | KISMİ — TUI erişilebilirliği.** NO_COLOR, kontrast, renk körlüğü, klavye, farklı terminal boyutu, Unicode/cell width, paste ve sade CLI alternatifi.
- [ ] **CLI-22 | P3 | ERTELENDİ — TUI mouse.** Klavye UX'i tamamlandıktan sonra terminal uyumu ve ihtiyaç varsa.
- [ ] **CLI-23 | P3 | ERTELENDİ — İsteğe bağlı update check.** Varsayılan network/telemetri yok; manuel veya opt-in sürüm kontrolü, proxy/offline davranışı; paket yöneticisiyle çakışma olmasın.
- [ ] **CLI-24 | P2 | ADAY — TUI/CLI parity.** Aynı ayar, verdict, cancellation, compile preview, replay ve capsule sözleşmesi; session ayarlarını koruma/gerekirse kalıcı config entegrasyonu.

## 9. Kurumsal ve platform uyumluluğu

Her madde, destek var/yok sonucunun kaydedileceği bağımsız kabul senaryosudur. Mevcut kodun desteklemediği varsayılmamalıdır.

- [ ] **COMP-01 | P1 | DOĞRULANMALI — go.work.** Çok modüllü workspace, workspace root ve modül seçimi; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-02 | P1 | DOĞRULANMALI — Nested modules.** Iç içe modüllerin keşfi, yanlışlıkla atlanan paketler; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-03 | P1 | DOĞRULANMALI — Private modules.** Özel repo auth ve secret redaction; network gereksinimi; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-04 | P1 | DOĞRULANMALI — Vendor mode.** -mod=vendor, offline dependencies; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-05 | P1 | DOĞRULANMALI — Build tags.** Platforma özgü testler, tag propagation; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-06 | P1 | DOĞRULANMALI — CGO.** C kütüphanesi, compiler, race ve fast runner davranışı; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-07 | P1 | DOĞRULANMALI — GOFLAGS.** Quoted argümanlar, runtime flags, fallback, timeout ve cancel; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-08 | P1 | DOĞRULANMALI — GOPROXY.** Kurumsal proxy, gonoproxy/goprivate politikaları; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-09 | P1 | DOĞRULANMALI — Air-gapped.** Önceden cache edilmiş bağımlılıklar, hiçbir gizli network gereksinimi olmaması; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-10 | P1 | DOĞRULANMALI — Read-only FS.** Doctor ve yazma gerektiren işlemlerde güvenli hata; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-11 | P1 | DOĞRULANMALI — Dirty Git tree.** Commit edilmemiş ve untracked kullanıcı değişikliklerini koruma; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-12 | P1 | DOĞRULANMALI — Git worktree.** Alternatif checkout ve lock/capsule kimliği; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-13 | P1 | DOĞRULANMALI — Shallow clone.** --changed/--base eksik git geçmişi ve açıklayıcı hata; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-14 | P1 | DOĞRULANMALI — Boşluklu yollar.** Shell argüman ve çalışma dizini doğruluğu; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-15 | P1 | DOĞRULANMALI — Unicode yollar.** Türkçe ve çok baytlı karakterler; windows/macos/linux; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-16 | P1 | DOĞRULANMALI — Windows uzun yollar.** Path length, junction, executable uzantıları; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-17 | P1 | DOĞRULANMALI — WSL.** Windows/linux dosya sistemi ve toolchain ayrımı; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-18 | P3 | DOĞRULANMALI — BSD.** Derleme ve terminal desteği; gerçek test olmadan destek iddiası yok; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-19 | P1 | DOĞRULANMALI — Platform/Go matrisi.** Native/target go floor, modern toolchain ve unsupported sürüm davranışı; fixture, sonuç ve sınırlamaları kaydet.
- [ ] **COMP-20 | P1 | DOĞRULANMALI — Monorepo.** Çok paketli, çok modüllü, farklı go sürümleri ve shared state; --jobs 1 alternatifi; fixture, sonuç ve sınırlamaları kaydet.

## 10. Test motoru, hipotezler ve algoritma araştırması

- [ ] **ENG-01 | P0 | DOĞRULANMALI — Mevcut dört hipotez.** Repeat/order/parallel/env için positive/negative, deterministic/probabilistic, skip/fail/partial, cross-process ve cross-package durumlarını kontrol et.
- [ ] **ENG-02 | P0 | DOĞRULANMALI — Fast runner differential.** `--fast` ve `--fast=false` aynı semantik, evidence, verdict ve capsule kimliği; GOFLAGS, `-race`, test2json, os.Exit, TestMain, custom wrappers ve yüksek çıktı durumları.
- [ ] **ENG-03 | P0 | DOĞRULANMALI — Witness doğruluğu.** Deterministik 1-minimaliteyi doğrula; olasılıksal durumda sadece gözlemlenen küçültme, bağımsız re-verification ve isolation precondition; yanlış polluter atfı olmasın.
- [ ] **ENG-04 | P0 | DOĞRULANMALI — Replay ve regression.** Buggy commit RED, fixed commit PASS, skip/incomplete ayrı, package build hatası exit 6; unsupported witness için yanlış compile garantisi verme.
- [ ] **ENG-05 | P1 | ADAY — GOMAXPROCS matrisi.** 1/2/4/8 gibi farklı CPU paralelliği, tekrar ve karşılaştırma; tek gözlemi kök neden diye etiketleme.
- [ ] **ENG-06 | P2 | ADAY — CPU scheduling / resource pressure.** Kontrollü yük, CPU/memory/disk pressure, ortam değişkenleri ve tekrarlanabilir protokol; ölçüm etkisini belirt.
- [ ] **ENG-07 | P2 | ADAY — Timing ve async.** Timeout, clock ve scheduling kaynaklı örnekler; Go `testing/synctest` ile deterministik test önerilerini araştır, otomatik düzeltme iddiası yok.
- [ ] **ENG-08 | P2 | ADAY — Randomness.** Seed ve rastgelelik kaynaklarını gözlemle; tekrar üretilebilir seed, global PRNG state, false attribution kontrolü.
- [ ] **ENG-09 | P2 | ADAY — Filesystem state.** Temp dosya, izin, CWD, paylaşılan dosya ve cleanup etkileri; fixture ile ölç.
- [ ] **ENG-10 | P2 | ADAY — Network koşulları.** Kontrollü local fixture, latency/error simulation; harici hizmetlerden kaynaklanan dalgalanmayı ayır, gerçek servisleri izinsiz etkileme.
- [ ] **ENG-11 | P2 | ADAY — Goroutine leak.** Önce/sonra profil, stack farkları ve test sırası etkileri; yardımcı kanıt, tek başına kök neden değil.
- [ ] **ENG-12 | P2 | ADAY — Timezone/locale.** TZ, locale ve ortam bağımlılığı fixture'ları; değerleri güvenli kaydet, platform farkları.
- [ ] **ENG-13 | P1 | ADAY — Sistematik test sıralaması.** Shuffle/random ile pairwise veya sistematik permütasyon yöntemlerini eşit bütçede karşılaştır; akademik literatür ve complexity.
- [ ] **ENG-14 | P2 | ADAY — Adaptive budget.** Geçmiş bulgu, hızlı test, failure sinyali ve yavaş paket önceliklendirmesi; sabit bütçeye göre recall, fairness, maliyet ve leakage kontrolü.
- [ ] **ENG-15 | P2 | ADAY — Checkpoint/resume.** Büyük taramada state, RNG, commit/config/toolchain identity, budget, atomik checkpoint ve resume eşdeğerliği; eski state ile yanlış sonuç üretme.
- [ ] **ENG-16 | P1 | DOĞRULANMALI — Budget ve concurrency.** Shared budget, deadline overshoot, deterministic result merge, `--jobs 1`, cancellation, partial evidence; incomplete scan hiçbir zaman clean sayılmasın.

## 11. İleri test stratejileri ve test kalitesi

- [ ] **TEST-01 | P0 | DOĞRULANMALI — Unit/integration/race.** Tüm mevcut testleri tekrar çalıştır, platform ve Go sürümü bazında kaydet; başarısızlıkları gider.
- [ ] **TEST-02 | P1 | ADAY — Fuzzing CI.** Mevcut fuzz target'ları envantere al; parser, capsule, report ve input validation için düzenli bounded fuzz; crash corpus ve regresyon fixture.
- [ ] **TEST-03 | P1 | ADAY — Property-based tests.** Minimization, fingerprint, budget, parser, schema ve round-trip invariants; deterministik seed ve reproducer.
- [ ] **TEST-04 | P2 | ADAY — Mutation testing.** Kritik paketlerde kontrollü mutation ile test gücünü ölç; coverage yüzdesi tek başına kalite göstergesi değil.
- [ ] **TEST-05 | P1 | ADAY — Differential tests.** Fast vs normal runner ve eski/yeni sürüm çıktıları; sadece gerçekten eşdeğer olması gereken alanları kıyasla.
- [ ] **TEST-06 | P2 | ADAY — Metamorphic tests.** Eşdeğer path, format, girdi sırası gibi dönüşümlerde sözleşme tutarlılığı; koşula bağlı farkları açıkla.
- [ ] **TEST-07 | P1 | ADAY — Fault injection.** Disk, process, network, timeout, permission, partial write; fixture ile kontrollü hata ve recovery.
- [ ] **TEST-08 | P1 | KISMİ — Golden tests.** Mevcut golden dosyaları koru; CLI help, JSON/SARIF/Markdown, capsule ve regression çıktısının uyumluluğunu genişlet.
- [ ] **TEST-09 | P1 | ADAY — Compatibility tests.** Eski capsule/baseline/CLI sürümleri, Go floor, farklı OS/arch ve consumer API sözleşmesi.
- [ ] **TEST-10 | P1 | ADAY — Installation tests.** Release ve tüm kurulum kanalları, offline/failed download, update ve uninstall, PATH, sürüm doğrulaması.
- [ ] **TEST-11 | P1 | ADAY — Stress tests.** Büyük test paketi, yüksek çıktı, çok worker, düşük disk/bellek; güvenli sınırlar.
- [ ] **TEST-12 | P2 | ADAY — Soak tests.** Uzun taramada process, fd, goroutine ve bellek büyümesi; cleanup ve checkpoint.
- [ ] **TEST-13 | P1 | ADAY — Self-hunt güvenilirliği.** Mevcut self-hunt ve repeat-sweep kapsam farklarını belgele; bütçe tükenmesini doğru başarısızlık say; kendi testleri kontrollü ve tekrarlanabilir olsun.
- [ ] **TEST-14 | P1 | ADAY — Coverage trend.** `make cover` çıktısı, paket bazlı coverage, kritik risk alanlarında test gücü ve trend; keyfi global eşik koymadan karar ver.

## 12. Bilimsel doğrulama ve bağımsız benchmark

Mevcut gerçek dünya deneyleri hedefli örneklerdir; tüm Go projeleri üzerindeki recall/false-positive oranını göstermez. Amaç doğrulanabilir evidence, adil karşılaştırma ve tekrar üretilebilir araştırmadır.

- [ ] **RES-01 | P1 | ADAY — Benchmark kapsamı.** 20–30 açık kaynak Go projesi önerilen ilk hedef; erişilebilirlik, lisans, farklı flake sınıfları ve proje boyutları. Başlangıçta mevcut depoda protokol, ayrı `emrelab/go-flake-benchmark` ancak kapsam gerektirirse.
- [ ] **RES-02 | P1 | ADAY — Ground truth dataset.** Buggy/fix commit, upstream issue/PR, test/paket, flake sınıfı, OS/Go, reproducer, bağımlılıklar, evidence ve lisans; doğrulanamayan örnekleri ayrı tut.
- [ ] **RES-03 | P1 | ADAY — Negatif kontroller.** Bilinen stabil fixture ve gerçek testler; deterministik hata, skip, build failure, incomplete ve düşük olasılıklı flake ayrı. 'Hiç hata gözlenmedi' stabilitenin kesin ispatı değildir.
- [ ] **RES-04 | P1 | ADAY — Bağımsız split.** Algoritma geliştirme seti ile değerlendirme setini ayır; aynı proje/defect sızıntısını ve seçilim yanlılığını önle.
- [ ] **RES-05 | P1 | ADAY — Baseline karşılaştırması.** Go test `-shuffle`, `-count`, `-race`, `-cpu`; gotestsum rerun; FlakeScope, flakestat gibi araçların gerçek kapsam ve sürümlerini doğrula, farklı görevleri aynı metrikle haksız kıyaslama.
- [ ] **RES-06 | P2 | ADAY — Literatür.** iDFlakies ve order-dependent flake/sistematik sıralama çalışmaları; Java ve Go veri setlerini karıştırma, kaynakları kaydet.
- [ ] **RES-07 | P1 | ADAY — Adil deney protokolü.** Eşit süre/run/CPU bütçesi, aynı test/commit/toolchain, seed ve sıcak/soğuk cache; çoklu tekrar, donanım ve raw logs.
- [ ] **RES-08 | P1 | ADAY — Tespit metrikleri.** Precision, recall, false-positive rate, false-negative ve inconclusive rate; pay/payda, örnek sayısı ve güven aralıkları; tamamlanamayanları gizleme.
- [ ] **RES-09 | P1 | ADAY — Zaman metrikleri.** Time to detection, time to reproduction, wall/CPU time, test/subprocess sayısı ve bütçe; dağılım ve medyan/p95.
- [ ] **RES-10 | P1 | ADAY — Witness metrikleri.** Reproduction rate, witness reduction ratio, deterministic minimality, probabilistic yeniden doğrulama, doğru polluter atfı.
- [ ] **RES-11 | P1 | ADAY — Regression metrikleri.** Üretilen testin buggy commit'te RED, fixed commit'te PASS olması; compile başarısı, unsupported ve skip oranlarını ayrı raporla.
- [ ] **RES-12 | P1 | ADAY — Kaynak metrikleri.** CPU, peak RSS, disk, subprocess, test süresi ve concurrency; makine farkı ve cache etkisi.
- [ ] **RES-13 | P1 | KISMİ — İstatistiksel yorum.** Wilson aralığı mevcut; bağımsızlık ve sabit hata olasılığı varsayımları, adaptive sampling, selection bias ve küçük n etkisini açıkla. `1-(1-p)^n` sadece uygun varsayımlarda kullanılır.
- [ ] **RES-14 | P1 | ADAY — Ölçüm ve analiz otomasyonu.** Ham JSON/CSV, sürümlü şema, seeds, manifest/checksum, script ve tekrar üretim talimatı; grafikler ham veriden üretilebilir olsun.
- [ ] **RES-15 | P1 | ADAY — Bağımsız yeniden üretim.** Başka geliştirici veya makine aynı commit ve protokolle sonuçları tekrar etsin; başarısız sonuçları da raporla.
- [ ] **RES-16 | P2 | ADAY — Dataset sürümleme.** datasets/fixtures/runners/baselines/protocols/results/analysis/reproduction/papers yapısı; veri lisansları ve değişmez ham kanıt.
- [ ] **RES-17 | P2 | ADAY — Akademik atıf.** CITATION.cff, yazar ve sürüm bilgileri; önceki kök dosya sorgusu 404, başka konumu kontrol et.
- [ ] **RES-18 | P2 | ADAY — Zenodo DOI.** Belirli sürümlerin arşivi, metadata, release/DOI eşlemesi ve tekrar üretim paketleri.
- [ ] **RES-19 | P2 | ADAY — Teknik makale.** Algoritma, tehditler/limitations, benchmark, reproducibility ve mevcut araçlardan farklar; kanıtlanmamış üstünlük iddiası yok.
- [ ] **RES-20 | P3 | ERTELENDİ — JOSS veya başka akademik yayın.** Araştırma uygunluğu, bağımsız kullanım/katkı, bilimsel değer ve güncel başvuru şartları karşılanırsa değerlendir.

## 13. Performans, ölçeklenebilirlik ve CI maliyeti

- [ ] **PERF-01 | P1 | ADAY — Benchmark scale matrisi.** 100 / 1.000 / 10.000 / 50.000 / 100.000 test; önerilen deney hedefleri, mevcut destek garantisi değil. Paket boyutu, output ve flake sıklığı değişsin.
- [ ] **PERF-02 | P1 | ADAY — End-to-end benchmark.** Clean/high-output, cold/warm, fast/normal runner, gerçek repo ve sentetik fixture; sadece bileşen microbenchmark'ı ile genelleme yapma.
- [ ] **PERF-03 | P1 | ADAY — Go pprof.** CPU/heap ve allocation profilleriyle darboğazları belirle; hassas profil verisini koru.
- [ ] **PERF-04 | P2 | ADAY — Go trace.** Concurrency/scheduler, blocking, worker ve subprocess beklemelerini analiz et.
- [ ] **PERF-05 | P1 | ADAY — Benchstat.** Sabit makine ve toolchain ile paired tekrarlar, varyans, raw benchmark ve önce/sonra kıyası.
- [ ] **PERF-06 | P1 | ADAY — Performans regresyon CI.** Güvenilir baseline, noisy runner politikası, kritik metrik eşikleri ve artifact saklama; gürültülü tek ölçümle release bloklama.
- [ ] **PERF-07 | P1 | ADAY — Worker optimizasyonu.** `--jobs` değerleri, paylaşılan harici state, CPU/memory cost; doğruluk ve tespit oranı korunmalı.
- [ ] **PERF-08 | P1 | KISMİ — Streaming ve kaynak sınırları.** v0.5.2 buffering/streaming iyileştirmelerini büyük log/raporla ölç; bounded memory, disk ve process limits.
- [ ] **PERF-09 | P2 | ADAY — Paket önceliği ve uzun tarama resume.** ENG-14/15 ile eşgüdüm; aynı bütçede sonuçları karşılaştır, performans uğruna kapsamı sessiz düşürme.
- [ ] **PERF-10 | P1 | ADAY — CI süre envanteri.** PR/nightly/release job başına wall/runner süresi, OS, hata tipi ve trend; belgelenen örnek Linux 18,8 dk + macOS 30,5 dk + Windows 69,3 dk = 118,6 runner-dk (self-hunt hariç; güncel fatura değil).
- [ ] **PERF-11 | P1 | ADAY — CI concurrency.** Aynı branch'in eski run'larını güvenli şekilde iptal et; release işlerini yanlış iptal etme, PR checks sonuçları ve artifact'ları koru.
- [ ] **PERF-12 | P1 | ADAY — Job timeout.** Ölçüm temelli `timeout-minutes`, Go test timeout ve global bütçe ilişkisi; takılı süreçlerin cleanup'ı.
- [ ] **PERF-13 | P2 | ADAY — Docs-only CI.** Gerçekten etkisiz değişikliklerde ağır işleri kontrollü azalt; required checks/pending ve release güvenliği testleri; docs drift her zaman uygun şekilde çalışsın.
- [ ] **PERF-14 | P2 | ADAY — CI hata ve maliyet analizi.** Timeout, infrastructure, deterministic failure, flake ve canceled sınıfları; performans raporları ve kısa teşhis dokümanları; test kapsamını koru.

## 14. Capsule geçmişi ve yerel Flake Registry

- [ ] **REG-01 | P2 | ADAY — Yerel registry modeli.** Var olan capsule/fingerprint üzerinden yerel kayıt; yeni backend veya zorunlu hesap yok. Önce report merge/diff ve schema ile ortak tasarım.
- [ ] **REG-02 | P2 | ADAY — Geçmiş alanları.** İlk/son görülme, etkilenen sürüm, test/paket, confirmed/suspected/incomplete, replay geçmişi, regression durumu.
- [ ] **REG-03 | P2 | ADAY — Düzeltme ve recurrence.** Fix commit, doğrulanmış resolved ile merely not observed ayrımı; regresyon tekrar ortaya çıkarsa işaretle.
- [ ] **REG-04 | P2 | ADAY — Yerel rapor/TUI.** Filter, arama, trend, geçmiş ve export; large store performance, schema migration ve privacy.
- [ ] **REG-05 | P2 | ADAY — Kanıt paylaşımı.** Sanitize, minimum gerekli metadata, import/validate, kullanıcı onayı, kaynak dosya korunması; gizli repo verisi otomatik gönderilmesin.

## 15. Dokümantasyon, açık kaynak yönetimi ve topluluk

- [ ] **OSS-01 | P1 | ADAY — README onboarding.** Net değer önerisi, hızlı başlangıç, gerçek install, örnek komut, limits, supported platform ve toolchain, güvenlik; beş dakikalık ilk başarı deneyimi.
- [ ] **OSS-02 | P1 | ADAY — Bug report formu.** Sürüm, OS/Go, command, expected/actual, redacted log/capsule ve minimal reproducer.
- [ ] **OSS-03 | P2 | ADAY — Feature request formu.** Problem, kullanım senaryosu, alternatif ve öncelik; gereksiz büyümeyi engelle.
- [ ] **OSS-04 | P1 | ADAY — Flaky test submission formu.** Upstream commit/fix, test, izin/lisans, minimal reproducer ve sanitize uyarısı; dataset süreciyle bağlantı.
- [ ] **OSS-05 | P1 | DOĞRULANMALI — PR template.** Test kanıtı, platform, uyumluluk, güvenlik ve docs/checklist; mevcut template varsa iyileştir.
- [ ] **OSS-06 | P2 | ADAY — CODE_OF_CONDUCT.md.** Uygun davranış politikası ve gerçek bildirim kanalı; önceki root dosya sorgusu 404, alternatif yerleri doğrula.
- [ ] **OSS-07 | P2 | ADAY — ROADMAP.md.** Bu backlog'un halka açık, gerçekçi ve öncelikli sürümü; planlanan özellikleri mevcut diye sunma.
- [ ] **OSS-08 | P2 | ADAY — SUPPORT.md.** Hata/özellik, kullanım soruları, güvenlik bildirimi ve destek sınırı; SECURITY/CONTRIBUTING ile tutarlı.
- [ ] **OSS-09 | P2 | ADAY — GOVERNANCE.md.** Karar, review ve yetki modeli; tek maintainer için hafif süreç, topluluk büyüyünce genişlet.
- [ ] **OSS-10 | P2 | ADAY — MAINTAINERS/CODEOWNERS.** Sorumluluk alanları ve gerçek onay yetkileri; branch rulesets ile tutarlılık.
- [ ] **OSS-11 | P2 | ADAY — ADR kayıtları.** Sıfır bağımlılık, fast runner, capsule, release, dağıtım, config ve güvenlik kararları; neden/alternatif/sonuç.
- [ ] **OSS-12 | P1 | ADAY — Release/compatibility/deprecation policy.** REL-09/CLI-11/12 ile tek kaynak; eski sürüm, migration, güvenlik yamaları ve uyum sözleşmesi.
- [ ] **OSS-13 | P2 | ADAY — GitHub Discussions.** Soru, öneri ve vaka paylaşımı için gerçek moderasyon ihtiyacı varsa aç.
- [ ] **OSS-14 | P1 | ADAY — Milestones/Projects.** Fazları ve görev ID'lerini takip et; birden fazla takip aracıyla tekrar eden bürokrasi oluşturma.
- [ ] **OSS-15 | P2 | ADAY — Issue etiketleri.** `good first issue`, `help wanted`, bug, security-sensitive, documentation, performance, research gibi uygun etiketler; gerçek katkı için açık kabul kriteri.
- [ ] **OSS-16 | P2 | ADAY — DCO kararı.** Katkı sahipliği/lisans politikası, mevcut Apache-2.0 şartları; ihtiyaç varsa DCO, gereksiz CLA/bürokrasi yok.
- [ ] **OSS-17 | P2 | ADAY — ADOPTERS.md.** Açık izin veya kamuya açık doğrulanabilir bilgiyle gerçek kullanıcılar; hayali kullanım veya kurumsal destek iddiası yok.
- [ ] **OSS-18 | P3 | ERTELENDİ — GitHub Sponsors/FUNDING.yml.** Gerçek topluluk ve bakım ihtiyacı oluşursa; temel kullanımı ücret duvarına alma planı yok.
- [ ] **OSS-19 | P1 | ADAY — Bağımsız kullanıcı onboarding.** Gerçek kullanıcılar rehbersiz kurup demo taraması yapsın; başarı, hata, süre ve geri bildirimleri kaydet.
- [ ] **OSS-20 | P2 | ADAY — Upstream katkı.** Gerçek flaky örneklere reproducer ve kanıtla katkı; upstream teşhisine doğru atıf, sonuçları abartma.

## 16. Ürün sitesi, keşfedilebilirlik ve kullanım ölçümü

- [ ] **WEB-01 | P2 | KISMİ — GitHub Pages.** Mevcut altyapının canlı site, mobil/masaüstü, link ve erişilebilirlik doğrulamasını yap.
- [ ] **WEB-02 | P2 | ADAY — Ürün sitesi.** Net başlık, hızlı kurulum, Docs, Benchmarks, GitHub, gerçek CLI/TUI demoları; örnek konsepti canlı sistem diye sunma.
- [ ] **WEB-03 | P2 | ADAY — Dokümantasyon navigasyonu.** Get started, installation, CLI reference, CI, security, limitations, troubleshooting, release notes, FAQ, gerçek dünya deneyleri, performans ve mimari.
- [ ] **WEB-04 | P2 | ADAY — Gerçek demo.** Mevcut GIF script'leriyle güncel binary'den kayıt, kısa örnek çıktı ve kopyalanabilir komut; yanlış veya sahte çıktı yok.
- [ ] **WEB-05 | P2 | ADAY — Benchmark sayfası.** Raw sonuç ve protokol linki, sürüm/commit, metodoloji, sınırlar; rakip üstünlüğü yalnızca ölçülmüşse.
- [ ] **WEB-06 | P2 | ADAY — Metadata ve keşif.** Repository description/topics, homepage, sosyal önizleme, Marketplace, pkg.go.dev, README badges; güncel ve gerçekten doğrulanabilir.
- [ ] **WEB-07 | P2 | ADAY — Awesome Go.** Güncel kabul kuralları sağlandığında başvur; kabul edilmeden listelenmiş iddiası yok.
- [ ] **WEB-08 | P2 | ADAY — Teknik tanıtım.** Hacker News, Reddit r/golang, Gopher Slack, Dev.to, LinkedIn; topluluk kurallarına uygun, şeffaf geliştirici kimliği ve gerçek örnekler; spam yok.
- [ ] **WEB-09 | P2 | ADAY — GitHub Traffic.** 14 günlük trafik penceresini düzenli olarak arşivle (yetki ve API sınırlarını doğrula); views/clones/referrers trendleri.
- [ ] **WEB-10 | P2 | ADAY — Release download metriği.** Asset bazlı indirme, yıldız/fork, issue/PR ve dış katkılar; download sayısının benzersiz/aktif kullanıcı sayısı olmadığını açıkça belirt.
- [ ] **WEB-11 | P2 | ADAY — Ürün metrikleri.** Bağımsız kurulum başarısı, gerçek flaky vaka, geri dönen kullanıcı geri bildirimi, resolved issues; zorunlu telemetri eklemeden ölçülebilenleri seç.
- [ ] **WEB-12 | P2 | ADAY — Konumlandırma.** "Reproducible evidence for flaky Go tests"; tespit + witness + replay + mümkünse regression. Kanıtlanmış yetenek, sınır ve doğruluk politikasını koru.

## 17. Bilinçli kapsam dışı / ertelenen fikirler

Bu kutular özellik tamamlandı anlamına gelmez; kararın tekrar gözden geçirilmesi veya bilinçli olarak kapatılması için tutulur.

- [ ] **DEF-01 | P3 | ERTELENDİ — Kubernetes dağıtımı.** Lokal CLI için gereksiz; gerçek kullanım gereksinimi olmadan başlamama kararını onayla.
- [ ] **DEF-02 | P3 | ERTELENDİ — Ayrı backend / bulut registry.** Yerel capsule yeterli olduğu sürece altyapı maliyeti ve veri güvenliği riski alma.
- [ ] **DEF-03 | P3 | ERTELENDİ — Kullanıcı hesapları / ücretli abonelik.** Mevcut ürün hedefinde gerek yok; kullanıcı talebi olmadan planlama.
- [ ] **DEF-04 | P3 | ERTELENDİ — Zorunlu telemetri.** Varsayılan olarak ekleme; opt-in bile ancak ölçülebilir fayda, şeffaflık ve privacy tasarımıyla.
- [ ] **DEF-05 | P3 | ERTELENDİ — Ayrı masaüstü GUI.** CLI/TUI ve IDE talepleri değerlendirilmeden başlama.
- [ ] **DEF-06 | P3 | ERTELENDİ — AI entegrasyonu.** Reproducible evidence ve deterministik doğruluk çekirdeğini güçlendir; AI zorunlu bağımlılık olmasın.
- [ ] **DEF-07 | P3 | ERTELENDİ — Gereksiz paket kanalı/rozet/araç.** Gerçek kullanıcı faydası ve bakım maliyeti kanıtı olmadan sadece GitHub bölümü doldurmak için ekleme; GHCR dahil.

## 18. Fazlar, bağımlılıklar ve release kapıları

Sürüm numaraları öneridir; SemVer ve iş kapsamına göre güncelle. P0 işlerin v0.6.0 öncesi ele alınması, güvenlik işlerinin v0.7.0'a kadar bekletilmemesi gerekir. Bağımsız araştırma paralel ilerleyebilir. P3 maddeleri v1.0 için zorunlu değildir.

| Faz | Önerilen sürüm / çıktı | Görev grupları | Çıkış koşulu |
|---|---|---|---|
| 0 | Denetim baseline | AUD, BASE, FIX | Envanter, sabit SHA, mevcut davranış ve kanıtlar; gerçek eksikler seçildi |
| 1 | Kritik düzeltme / patch | REL P0, SEC P0, ACT P0, ENG P0 | Doğrulanmış kritik riskler çözülmüş veya açıkça kabul edilmiş; binary ve Action regresyonları geçiyor |
| 2 | v0.6.0 — Dağıtım | REL, PKG öncelikli, CLI completion/man, docs | Homebrew ve installer temiz ortamda başarılı; Scoop kapsamı kararlaştırılmış; release pipeline güvenli |
| 3 | v0.7.0 — Güvenlik ve güvenilirlik | SUP, SEC, TEST, COMP | Güvenlik ayarları ve supply chain kanıtı; risk bazlı test matrisi |
| 4 | v0.8.0 — Bilimsel değerlendirme | RES, PERF, ENG deneyleri | Dataset/protokol, bağımsız doğrulama, temel karşılaştırma, güvenilir metrikler |
| 5 | v0.9.0 — Ürün entegrasyonları | CLI, ACT, REG, COMP, OSS/WEB | Kararlı veri/CLI sözleşmeleri, kurumsal senaryolar ve CI örnekleri |
| 6 | v1.0.0 — Kararlı sürüm | tüm ilgili P0/P1, bağımsız kullanıcılar | Aşağıdaki kararlı sürüm kabul listesi; P2/P3 gerekçeli olarak ertelenebilir |

### 18.1 Kararlı sürüm kabul listesi

- [ ] **GATE-01 | P0 — Kritik riskler.** Açık doğrulanmış P0 hata yok; kalan riskler belgeli ve release kararı açık.
- [ ] **GATE-02 | P0 — Doğruluk.** Clean/confirmed/suspected/partial/broken/skipped/incomplete durumları, replay/compile ve budget/cancel davranışları doğru; sahte kesinlik yok.
- [ ] **GATE-03 | P0 — Güvenlik.** Kullanıcı dosyaları ve secret'lar korunuyor; güvenli input/artefact/path/process testleri geçiyor; privilege sınırları belgeli.
- [ ] **GATE-04 | P1 — Dağıtım.** Native kabul, checksum/attestation, post-release ve desteklenen tüm kurulum yöntemleri geçiyor; install/upgrade/rollback dokümanı güncel.
- [ ] **GATE-05 | P1 — Uyumluluk.** OS/arch, Go floor, CLI ve schema/exit code contract, eski veriler, desteklenmeyen senaryolar açık.
- [ ] **GATE-06 | P1 — Bilimsel kanıt.** Bağımsız testler, pozitif/negatif kontroller, tekrarlanabilir benchmark, metrikler ve limitations; gözlemlenmemişi kanıt sayma.
- [ ] **GATE-07 | P1 — Performans.** Clean ve flake senaryolarında regresyon kontrolü, kaynak sınırları ve CI güvenilirliği; karşılaştırmalar adil.
- [ ] **GATE-08 | P1 — Ürün.** Bağımsız kullanıcı onboarding, güncel docs, gerçek demo, destek ve güvenlik bildirimi kanalı; sıfır gereksiz zorunlu servis.
- [ ] **GATE-09 | P1 — Bakım.** Release/compatibility/security politikası, issue/PR akışı, backlog ve sorumlu kararları; P2/P3 borçları açıkça işaretle.

## 19. Referanslar ve inceleme kanıtları

### Depo kaynakları (önceki sohbetlerde okunan veya belgelenen)

- [README](https://github.com/emrelab/go-flake-hunter/blob/main/README.md)
- [Releases](https://github.com/emrelab/go-flake-hunter/releases)
- [Release workflow](https://github.com/emrelab/go-flake-hunter/blob/main/.github/workflows/release.yml)
- [CI workflow](https://github.com/emrelab/go-flake-hunter/blob/main/.github/workflows/ci.yml)
- [Nightly workflow](https://github.com/emrelab/go-flake-hunter/blob/main/.github/workflows/nightly.yml)
- [Composite Action](https://github.com/emrelab/go-flake-hunter/blob/main/action.yml)
- [Dependabot](https://github.com/emrelab/go-flake-hunter/blob/main/.github/dependabot.yml)
- [Makefile](https://github.com/emrelab/go-flake-hunter/blob/main/Makefile)
- [SECURITY](https://github.com/emrelab/go-flake-hunter/blob/main/SECURITY.md)
- [CONTRIBUTING](https://github.com/emrelab/go-flake-hunter/blob/main/CONTRIBUTING.md)
- [CHANGELOG](https://github.com/emrelab/go-flake-hunter/blob/main/CHANGELOG.md)
- [CLI reference](https://github.com/emrelab/go-flake-hunter/blob/main/docs/REFERENCE.md)
- [TUI](https://github.com/emrelab/go-flake-hunter/blob/main/docs/TUI.md)
- [CI reproduction](https://github.com/emrelab/go-flake-hunter/blob/main/docs/CI-REPRO.md)
- [Architecture](https://github.com/emrelab/go-flake-hunter/blob/main/docs/ARCHITECTURE.md)
- [Performance](https://github.com/emrelab/go-flake-hunter/blob/main/docs/PERFORMANCE.md)
- [Real-world evidence](https://github.com/emrelab/go-flake-hunter/blob/main/docs/real-world/README.md)

### Dış referanslar (uygulamadan önce güncel gereksinimleri yeniden kontrol et)

- [Homebrew — Taps](https://docs.brew.sh/Taps), [Formula Cookbook](https://docs.brew.sh/Formula-Cookbook), [Acceptable Formulae](https://docs.brew.sh/Acceptable-Formulae)
- [GitHub Container Registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)
- [GitHub artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations), [GitHub Actions security](https://docs.github.com/en/actions/security-for-github-actions)
- [Go modules reference](https://go.dev/ref/mod), [Go tool directive](https://go.dev/doc/go1.24), [Go fuzzing](https://go.dev/doc/security/fuzz/), [testing/synctest](https://pkg.go.dev/testing/synctest)
- [GoReleaser](https://goreleaser.com/), [Scoop](https://scoop.sh/), [WinGet](https://learn.microsoft.com/en-us/windows/package-manager/), [mise](https://mise.jdx.dev/)
- [OpenSSF Scorecard](https://scorecard.dev/), [OSPS Baseline](https://baseline.openssf.org/), [OpenSSF Best Practices](https://www.bestpractices.dev/), [SLSA](https://slsa.dev/), [Sigstore](https://www.sigstore.dev/)
- [actionlint](https://github.com/rhysd/actionlint), [zizmor](https://docs.zizmor.sh/), [ShellCheck](https://www.shellcheck.net/), [Gitleaks](https://github.com/gitleaks/gitleaks), [OSV-Scanner](https://google.github.io/osv-scanner/)
- [CLI Guidelines](https://clig.dev/), [NO_COLOR](https://no-color.org/), [JSON Schema](https://json-schema.org/)
- [gotestsum](https://github.com/gotestyourself/gotestsum), [FlakeScope](https://www.aarinbasu.com/work/flakescope), [flakestat](https://flakestat.com/), [iDFlakies](https://sites.google.com/view/flakytestdataset)
- [Zenodo](https://zenodo.org/), [Citation File Format](https://citation-file-format.github.io/), [Journal of Open Source Software](https://joss.theoj.org/)
- [GitHub repository traffic](https://docs.github.com/en/repositories/viewing-activity-and-data-for-your-repository/viewing-traffic-to-a-repository)

Bu harici bağlantılar önceki araştırmalarda anılan referans ve başlangıç noktalarını bir araya getirir; bu dosyayı oluştururken yeni web taraması yapılmadı. Araçların güncel kabul, güvenlik ve sürüm gereksinimleri ilgili göreve başlamadan önce doğrulanmalıdır. Depoda değişiklik yapılmadı.

## 20. İlk uygulama sırası (özet)

1. AUD-01–07 ile gerçek envanteri sabitle, mevcut özellikleri yeniden yazma.
2. FIX maddeleri, release binary kabul testi, Action izolasyonu ve kritik güvenlik risklerini doğrula.
3. Homebrew Tap + güvenli installer + shell completion + gerçek kurulum testi yap.
4. Scoop, Go Tool yöntemi ve diğer dağıtımları ihtiyaca göre ekle; GHCR şimdilik ertelensin.
5. Supply chain, schema, CI/kurumsal uyumluluk ve ileri testleri tamamla.
6. Benchmark, bilimsel ölçüm ve bağımsız kullanıcı doğrulamasını yürüt.
7. Kararlı sürüme yaklaşırken v1.0 kabul kapılarını kullan. Yeni özellik sayısı değil, kanıtlanmış doğruluk ve gerçek kullanıcı faydası başarı ölçütü olsun.
