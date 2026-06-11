# LinkedIn Paylaşımı — beacon v1.0.0

**Görsel:** ![beacon status page](./screenshots/beacon-status-page.png)

---

## Paylaşım Metni

Sunucu ve servis izleme (uptime monitoring) süreçlerinde her zaman aynı paradoksa düşüyoruz: İzlediğimiz sistemlerin çökmemesi için kurduğumuz araçlar, çoğu zaman izledikleri sistemlerden daha hantal ve daha fazla kaynak (RAM/CPU) tüketiyor.

Uptime Kuma veya benzeri yapılar harika araçlar; ancak sadece "Bu API ayakta mı?" veya "Veritabanı portu açık mı?" sorusunun cevabını almak için devasa bir Node.js runtime'ına, birden fazla konteynere veya karmaşık konfigürasyon dosyalarına ihtiyacımız olmamalı.

Bu pragmatik ihtiyaçtan yola çıkarak geliştirdiğim yeni açık kaynaklı projem yayında: **beacon 🚦**

beacon, tamamen Go ile yazdığım; sıfır konfigürasyon (zero-config), tek bir çalıştırılabilir dosya (single-binary) olarak çalışan ve kendi veritabanını (SQLite) içinde barındıran hafif bir uptime izleme aracıdır. Toplam boyutu sadece ~17 MB.

**Operasyonel olarak neyi çözüyor?**
CGo veya harici bir bağımlılık gerektirmez. Sunucunuza atar, çalıştırır ve saniyeler içinde HTTP, TCP ve ICMP (Ping) hedeflerinizi izlemeye başlarsınız. Kesinti anlarında (up→down) sadece durum değiştiğinde webhook üzerinden (Slack/Discord/Telegram vb.) anlık uyarı alırsınız.

**Eğitici Senaryo: Yeni Bir Ağı Saniyeler İçinde Keşfetmek**
Yeni bir sunucu veya ağ altyapısı devraldığınızı düşünün. beacon içindeki yerleşik Auto-discovery (Otomatik Keşif) motoru sayesinde, 100 eşzamanlı worker (işçi) ile ağı tarayabilir ve açık TCP portlarını anında izlemeye alabilirsiniz:

```bash
beacon discover 10.0.0.5 --add --interval 30
```

**Hemen Denemek İsteyenler İçin Çapraz Platform (Cross-Platform) Başlangıç:**

Aşağıdaki komutlarla kendi ortamınızda (hiçbir kurulum yapmadan) test edebilirsiniz:

🍎 **Mac OS / 🐧 Linux (Terminal):**
```bash
# Binary'i indir ve çalıştır
curl -L https://github.com/oguzhankalelioglu/beacon/releases/latest/download/beacon-linux-amd64 -o beacon && chmod +x beacon
./beacon add api https://api.example.com/health
./beacon serve --addr :8080
```

🪟 **Windows (PowerShell):**
```powershell
# Binary'i indir ve çalıştır
Invoke-WebRequest -Uri "https://github.com/oguzhankalelioglu/beacon/releases/latest/download/beacon-windows-amd64.exe" -OutFile "beacon.exe"
.\beacon.exe add api https://api.example.com/health
.\beacon.exe serve --addr :8080
```

Eğer uzun soluklu bir operasyon yönetiyorsanız, Linux ortamlarında standart bir systemd servisi olarak da arka planda sessizce çalışmaya devam eder.

Siz kendi operasyonlarınızda sistem ayakta kalma durumunu (uptime) izlemek için hangi araçları tercih ediyorsunuz? Konteyner tabanlı ağır çözümleri mi, yoksa bu tarz native (yerel) ve minimal mimarileri mi?

Proje kodlarına ve dökümantasyona buradan ulaşabilirsiniz:
**https://github.com/OguzhanKalelioglu/beacon**

`#Golang` `#UptimeMonitoring` `#ITOperations` `#SystemAdministration` `#OpenSource` `#DevOps` `#BuildInPublic` `#SoftwareEngineering` `#Beacon`

---

## Paylaşım Planı

- **Hedef:** LinkedIn (VitaDermaNews page veya kişisel profil)
- **Postiz Integration ID:** 4 (LinkedIn)
- **Tarih:** Pazartesi, 15 Haziran 2026, 09:00 (Türkiye saati)
- **Resim:** Yukarıdaki beacon status page screenshot
- **Görünürlük:** Public

## Sonraki Adımlar

1. **Postiz API key** ver → ben `POST /api/public/v1/posts` ile schedule'leyeyim
2. Hermes cron: Pazartesi 09:00'da her hafta otomatik tetiklenecek workflow kur
