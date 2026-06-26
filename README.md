# 🩺 dotenv-doctor

`.env` dosyalarını doğrulayan, yaygın hataları tespit eden ve bir
`.env.example` şablonuyla karşılaştırarak eksik değişkenleri bulan
komut satırı aracı. CI/CD pipeline'larında veya pre-commit hook olarak
kullanılabilir.

## Özellikler

- 🔍 Sözdizimi hataları: eşittir işareti eksik satırlar
- 🔁 Tekrarlanan değişken tanımlarını tespit etme
- 📛 Standart olmayan değişken adlandırmasını (`BUYUK_HARF` önerisi) işaretleme
- 🕳️ Boş değerleri ve placeholder/örnek değerleri (`your_api_key_here`
  gibi) tespit etme
- 💬 Tırnaksız boşluklu değerleri uyarma (yaygın bir parser hatası kaynağı)
- 📋 `--example` ile `.env.example` şablonuna göre eksik/fazla
  değişkenleri bulma
- 🔐 `.gitignore` kontrolü — `.env`'in yanlışlıkla commit'lenme riskini uyarma
- ✅ CI için uygun exit code (hata varsa 1, yoksa 0)

## Kurulum

```bash
go build -o dotenv-doctor .
```

## Kullanım

```bash
# Temel kontrol
dotenv-doctor .env

# .env.example şablonuyla karşılaştır
dotenv-doctor .env --example .env.example

# Uyarıları da hata say (CI'da daha katı kontrol için)
dotenv-doctor .env --strict

# .gitignore kontrolünü atla
dotenv-doctor .env --no-gitignore-check
```

| Parametre | Açıklama |
|---|---|
| `--example` | Karşılaştırılacak `.env.example` dosyası |
| `--strict` | Uyarıları da hata olarak say (exit code etkilenir) |
| `--no-gitignore-check` | `.gitignore` kontrolünü atla |

## Örnek çıktı

```
🩺 dotenv-doctor — .env
Toplam değişken: 8

  ✗ .gitignore dosyası bulunamadı — .env dosyası yanlışlıkla commit'lenebilir!
  ⚠ [satır 2] 'API_KEY' placeholder/örnek değer içeriyor gibi görünüyor: "your_api_key_here"
  ⚠ [satır 3] 'EMPTY_VAR' boş değere sahip
  ✗ [satır 6] 'DUPLICATE_KEY' birden fazla tanımlanmış (önceki tanım: satır 5)
  ✗ 'NEW_REQUIRED_VAR', .env.example'da var ama .env'de eksik

3 hata, 2 uyarı
```

## CI/CD entegrasyonu

```yaml
# GitHub Actions örneği
- name: Validate .env
  run: |
    go build -o dotenv-doctor .
    ./dotenv-doctor .env --example .env.example --strict
```

Hata bulunduğunda (`exit code 1`) pipeline başarısız olur, bu sayede
eksik veya hatalı yapılandırma değişkenleri deploy öncesi yakalanır.

## Lisans

MIT


---

> Made in [discord.gg/codeshare](https://discord.gg/codeshare) · [astra-dev.com.tr](https://astra-dev.com.tr)
