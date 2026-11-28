# Smart Campaign Composer (Insider One · AI Developer Case Study · 2026)

Kaynak: Insider One'ın paylaştığı case sayfası, 27 Kasım 2026. Teslim 7 gün.

Pazarlamacının doğal dille yazdığı bir kampanya isteğini Claude ile hedef kitleye ve SMS ve email mesajlarına çeviren; onaya sunan ve gönderip durumunu canlı gösteren uçtan uca bir sistem.

- Frontend: Vue.js
- Backend: Go veya PHP
- LLM: Claude API

## İş bağlamı

Insider One müşterileri her gün milyonlarca kişiye SMS ve email gönderiyor. Bir kampanya hazırlamak için kitleyi tanımlamak, her kanal için metin yazmak ve karakter limitlerine uymak gerekiyor. Pazarlamacı yalnızca ne istediğini yazar, gerisini Claude önerir, son kararı insan verir.

## Kullanıcı akışı

Örnek brief: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."

1. Kitle çıkarılır: Claude brief'ten bir segment kuralı üretir, arayüz kaç kişiye gideceğini gösterir.
2. Mesajlar üretilir: SMS ve email içeriği ekrana stream edilerek akar.
3. İnsan onaylar: pazarlamacı önizler, gerekirse düzenler ve onaylar.
4. Gönderilir: mesajlar kuyruk üzerinden mock provider'a gönderilir.
5. Canlı izlenir: dashboard gönderim durumunu gösterir.

Gerçek kimseye mesaj gitmez. Alıcılar sahte kullanıcılardır, gönderim mock provider'a yapılır.

## Fonksiyonel gereksinimler

Kitle
- Claude'un ürettiği segment kuralı backend'de doğrulanır; LLM çıktısı doğrudan SQL olarak çalıştırılmaz.
- İzni olmayan kullanıcıya o kanaldan mesaj gönderilmez.

İçerik
- SMS en fazla 160 karakter, email konusu en fazla 80 karakter.
- `{{first_name}}` gibi kişiselleştirme değişkenleri desteklenir.

Gönderim
- Asenkron kuyruk, kanal başına saniyede en fazla 100 mesaj.
- Aynı kişiye aynı mesaj iki kez gitmez. Retry stratejisi tasarlanır.

Takip
- Canlı gönderim durumu, metrics ve health check endpoint'leri.

## AI gereksinimleri (en önemli kısım)

- Doğrulama: Claude'un çıktısı yapılandırılmış (JSON) olmalı ve backend'de kontrol edilmeli.
- Test edilebilirlik: testler gerçek API key olmadan, mock bir LLM ile çalışmalı.

## Kaynaklar

- API key `.env` içindeki `ANTHROPIC_API_KEY`'den okunur; repoda `.env.example` bulunur.
- Sahte kullanıcı verisi: birkaç bin kullanıcılık seed (alanlar bize kalmış: ad, email, telefon, şehir, alışveriş geçmişi, kanal izinleri gibi).
- Mock SMS/email provider: zaman zaman hata, gecikme ve 429 döndürmeli.

## Teknoloji

Frontend Vue.js, backend Go veya PHP. Veritabanı, kuyruk ve kütüphaneler serbest.

## Teslim edilecekler

- GitHub veya GitLab repository
- `docker compose up` ile tek komutla kurulum (seed ve mock provider dahil)
- `make test` ile çalışan testler
- `README.md`: kurulum ve kısa mimari özeti
- `DECISIONS.md`: önemli kararlar ve nedenleri
- `ai-sessions/`: Claude oturum export'ları

Kapsam notu: her şeyi yapmak yerine çekirdek akış sağlam olsun, yetişmeyenler README'de belirtilsin.

## Bonus (isteğe bağlı)

Zamanlanmış gönderim, A/B varyantları, kullanıcının diline göre içerik, CI pipeline.

## AI araçları

Claude Code, Cursor vb. serbest, bekleniyor. Tüm oturumların export'ları `ai-sessions/` altına (Claude Code'da `/export`, claude.ai'da paylaşım linki). API key ve kişisel bilgiler temizlenir. Kayıtlar AI kullanım miktarına göre değil, problemi ele alış ve çıktıyı doğrulama biçimine göre okunur.

## Değerlendirme

LLM entegrasyonu %25 · Mimari ve kararlar %20 · Backend güvenilirliği %20 · Frontend %20 · Test ve kod kalitesi %15

## Mailden ek beklentiler (özet)

- AI'ı yönlendirme, önerileri sorgulama, üretilen kodu anlama ve doğrulama
- Mimari kararların nedeni ve alternatifleri DECISIONS.md'de
- Happy path yetmez: AI çıktısının güvenli işlenmesi, veri doğrulama ve izinler, eşzamanlı ve tekrar eden istekler, hata ve retry, gönderim güvenilirliği
- Testler olumlu ve olumsuz senaryolar; README adımlarıyla müdahalesiz kurulum; mock servislerle key'siz test; frontend ve backend bütünlüklü
- CLAUDE.md, rules, skills, hooks kullanılıyorsa gerçekten projeye hizmet etmeli
- Yetişmeyen ve bilinçli kapsam dışı bırakılanlar README'de
- Olumluysa 30 dk review görüşmesi
