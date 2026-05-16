# KARE Rehber Web Sitesi

PDF'deki KARE-Rehber uygulamasi akislari temel alinarak hazirlanmis minimalist, renkli ve animasyonlu Go web sitesi.

## Icerik

- Ogrenci, koc ve koordinator kayit surecleri
- Admin yetkileri, eslestirme ve SMS akis vurgulari
- Koc gorus notu, veli gorunurlugu ve log takibi anlatimi
- Raporlama, istatistik ve mesajlasma bolumleri
- KARE logosundaki mavi, turuncu, yesil ve gri renk paleti
- Çalışan giriş, panel, başvuru, görüş, mesaj ve raporlama API'leri
- Canlı uygulamadan çıkarılan ek akışlar: kullanıcı yönetimi, öğrenci-koç/koordinatör eşleştirme, haftalık not, koç gecikme takibi, veli görünürlüğü, geri bildirim yazışması ve demo SMS kayıtları
- Gerçek KARE API entegrasyonu: `https://apikare.ulued.org`
- İl ve ilçe seçimleri gerçek API'den çekilir

## Sayfalar

- `/` tanitim ve urun ozeti
- `/login` giris ekrani
- `/panel` giris gerektiren yonetim paneli
- `/ogrenci-kayit-formu` ogrenci kayit formu
- `/koc-on-basvuru` rehber ve kocluk basvuru formu
- `/kayit/ogrenci` canlı uygulama uyumlu öğrenci kayıt yolu
- `/kayit/koc` canlı uygulama uyumlu koç başvuru yolu

## Giriş

```text
Gerçek KARE kullanıcıları telefon ve şifreleriyle giriş yapabilir.

Admin:       05557770042 / kare2027
Koc:         05550000001 / koc2027
Koordinator: 05550000002 / vakif2027
Ogrenci:     05551234567 / ogrenci2027
Veli:        05559876543 / veli2027
```

## API endpointleri

- `POST /api/login`
- `POST /api/logout`
- `GET /api/me`
- `GET /api/dashboard`
- `POST /api/applications/student`
- `POST /api/applications/coach`
- `POST /api/meetings`
- `PATCH /api/meetings/{id}/approve`
- `POST /api/messages`
- `GET|POST /api/users`
- `GET|POST /api/assignments`
- `GET|POST /api/weeks`
- `POST /api/weeks/auto-close`
- `GET|POST /api/weekly-notes`
- `PATCH /api/weekly-notes/{id}`
- `PATCH /api/weekly-notes/{id}/approve`
- `GET|POST /api/feedback`
- `POST /api/feedback/{id}/reply`
- `POST /api/feedback/{id}/close`
- `POST /api/sms/credentials`
- `POST /api/sms/bulk`
- `GET /api/options`
- `GET /api/locations/cities`
- `GET /api/locations/districts?ilId=16`
- `GET /api/remote/tasks`
- `POST /api/remote/tasks/update`

Başvuru verileri bellek içi store'a kaydedilir ve gerçek KARE kayıt API'lerine de iletilir. Varsayılan API adresi:

```text
https://apikare.ulued.org
```

Farklı bir API adresi için:

```bash
KARE_API_BASE=https://api-adresi.example.com go run .
```

## Calistirma

```bash
go run .
```

Ardindan:

```text
http://localhost:8080
```

Port degistirmek icin:

```bash
PORT=3000 go run .
```
