# Görev A - Üye 1 Çalışma Planı (4 kişilik grup)

## Sorumluluk

`dugum/disk.go` içindeki `DiskDepo` yazma ve kurtarma kapsamını Üye 1 yürütür:

- `metin.dat` ve `vektor.dat` dosya biçimleri
- Yazma sırası ve `fsync`
- İdempotent kayıt
- CRC doğrulama
- Bozuk veya yarım kayıtların `ftruncate` ile kesilmesi
- T3 düğüm tarafı
- M2 ölçümü

Arama, `mmap` büyütme ve eşzamanlılık Üye 2'nin sorumluluğudur. Üye 1, dosya biçimini Üye 2 ile ilk haftada ortaklaştırır.

## Çalışma Akışı

1. Küçük, derlenebilir parçalar halinde ilerle.
2. Her hafta bir teslim noktası belirle ve o noktayı testle.
3. Diske yazarken iki dosya için yazma sırasını değiştirme.
4. `nil` yalnızca metin ve vektör her ikisi de kalıcı olduktan sonra dönecek.
5. Aynı `id` tekrar geldiğinde disk değişiklikleri olmadan `nil` dön.

## 1. Hafta - 30 Kasım-6 Aralık

- Dosya biçimini Üye 2 ile kararlaştır.
- `AcDiskDepo` için dosyaları açma ve oluşturma kodunu uygula.
- `metin.dat` için little-endian başlık ve CRC32 alanını hazırla.
- `vektor.dat` için id + 384 float32 sabit kayıt boyunu doğrula.
- `Kaydet` için yazma sırasını uygula:
  1. `metin.dat` append
  2. `metin.dat` fsync
  3. `vektor.dat` append
  4. `vektor.dat` fsync
- Aynı id için idempotent davranış ekle.
- **Hafta sonu doğrulaması:** 100 kayıt yaz, dosya boylarını ve kayıt sayılarını kontrol et.

## 2. Hafta - 7-13 Aralık

- Açılışta `metin.dat` dosyasını baştan tara.
- Kayıt başlığını kontrol et, metni CRC32 ile doğrula.
- `id -> ofset` haritasını geçerli kayıtlardan oluştur.
- Sondaki yarım veya bozuk kaydı son geçerli kayıt sonuna kırp.
- `vektor.dat` boyunun 1544'ün katı olup olmadığını kontrol et.
- Uygun kaldırma/kontrol stratejisiyle metin ile vektör arasındaki farkı ele al.
- M2 için `Kaydet` hızını:
  - her kayıt için metin ve vektör dosyalarında `fsync` ile,
  - yalnızca ölçüm sürümünde `fsync` olmadan
  ölç.
- En az 3 tekrar al; işlemci, disk, işletim sistemi ve Docker/Linux ortamını kaydet.
- **Hafta sonu doğrulaması:** Bozuk dosya üzerinde kurtarma çalışır ve `fsync`'siz sürümün teslim edilen kodda kullanılmadığı görülür.

## 3. Hafta - 14-20 Aralık

- T3 düğüm tarafı senaryosunu hazırla:
  - yoğun ADD yükü başlat,
  - rastgele düğümü `kill -9` ile öldür,
  - düğümü yeniden başlat,
  - koordinatörden alınmış her id için `Getir` çağır.
- Kurtarma sırasında yarım metin ve yarım vektör durumlarına odaklan.
- Eşzamanlı `Kaydet`/`Ara` değişikliğinin Üye 2 ile kilitleme konusunda uyumlu çalışmasını sağla.
- M2 sonuçlarını ilk yorumlarla README taslağına ekle.
- **Hafta sonu doğrulaması:** T3'te `OK` almış kayıtlar yeniden başlatmadan sonra okunur.

## 4. Hafta - 21-27 Aralık

- `.env` içinde `DEPO=disk` ve koordinatörde shard düzeniyle uçtan uca deneme yap.
- T3'te bulunmuş hataları düzelt.
- Başarılı ve başarısız `Kaydet` yollarını tekrar test et.
- M2 sonuçlarında en az 3 tekrarın ortalamasını hesapla.
- README için tasarım kararlarını yaz:
  - dosya düzeni,
  - yazma sırası,
  - CRC kontrolü,
  - yarım/bozuk kayıt kesme stratejisi,
  - dosyalar arasındaki tutarsızlık stratejisi,
  - `fsync` gerekliliği ve M2 yorumu.
- **Hafta sonu doğrulaması:** İki dosya dosya sisteminden güvenli şekilde silinip yeniden oluşturulabiliyor.

## 5. Hafta - 28 Aralık-3 Ocak

- Kodu temizle ve gereksiz geçici değişkenleri kaldır.
- Son entegre testleri çalıştır.
- M2 tablo ve yorumunu tamamla.
- T3 kanıtını (önceki/sonraki kayıt sayıları, örnek GET sonuçları) kaydet.
- README "İş bölümü" başlığına Üye 1 sorumluluklarını ekle.
- Teslimden önce `v1.0` etiketi kontrolü için değişiklikleri commit et.
- **Teslim ölçütü:** 3 Ocak 23.59'a kadar `main` ve `v1.0` güncel.

## Tanım

Görev tamamlanmış sayılır ancak:

- `DiskDepo` derleniyor ve `Depo` arayüzünü tamamen uyguluyor.
- `metin.dat` ve `vektor.dat` append-only yazılıyor.
- Her kayıtta istenen `fsync` sırası korunuyor.
- İdempotent kayıt diske ekleme olmadan dönüyor.
- CRC bozucu kayıt yeniden açılışta atlanıyor veya kesiliyor.
- T3 düğüm tarafında `OK` almış her id yeniden başlatmadan okunuyor.
- M2 için en az 3 tekrarın ortalaması ve yorumu kaydedilmiş.
