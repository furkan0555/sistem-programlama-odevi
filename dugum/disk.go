package dugum

// ★★★ BU DOSYA SİZİN YAZACAĞINIZ KISIMDIR (Görev A: sistem çağrılarıyla diske yazma) ★★★
//
// DiskDepo, Depo arayüzünü (depo.go) diske yazarak gerçekleştirmektedir. Düğüm
// "-depo disk" parametresiyle (docker-compose.yml'de DEPO=disk) bu depoyu kullanmaktadır.
// Bütün ayrıntılar ödev dokümanının "Görev A" bölümündedir. Özet:
//
// DOSYALAR (veri klasöründe, ikisi de yalnızca sona ekleme ile yazılmaktadır):
//
//	metin.dat   [id: uint64][uzunluk: uint32][crc32: uint32][metin: uzunluk bayt]
//	vektor.dat  [id: uint64][384 × float32]            (sabit 1544 bayt)
//
//	Bütün sayılar little-endian'dır. crc32, metin baytlarının IEEE CRC32 değeridir.
//
// KAYDET (yazma sırası değiştirilmemelidir):
//
//  1. metin.dat sonuna ekleyiniz → fsync
//  2. vektor.dat sonuna ekleyiniz → fsync
//  3. Ancak bundan sonra nil döndürünüz.
//
//	Aynı id ikinci kez gelirse diske yazmadan nil döndürünüz.
//
// AÇILIŞ (kill -9 sonrası kurtarma):
//
//  1. metin.dat'ı baştan okuyunuz, her kaydın CRC'sini doğrulayınız ve bellekte
//     id → dosya ofseti haritasını kurunuz. Sondaki yarım ya da bozuk kaydı
//     ftruncate ile kesiniz.
//  2. vektor.dat boyutu 1544'ün katı değilse sondaki yarım kaydı kesiniz.
//     (metin.dat'ta olmayan id'lerin vektörleri ne olacak? Kurgulayınız.)
//  3. vektor.dat'ı mmap ile belleğe eşleyiniz.
//
// ARA:
//
//	mmap edilmiş vektor.dat üzerinde brute-force iç çarpım yapınız (vektor.IcCarpim,
//	vektor.EnIyiK hazırdır). Dosya büyüdükçe eşlemenin nasıl genişletileceğini
//	kurgulayınız ve README'de açıklayınız. Ara sürerken Kaydet gelebilmektedir.
//
// Kullanılabilecek paketler: os, syscall, golang.org/x/sys/unix, encoding/binary,
// hash/crc32, sync. Hazır veritabanı kütüphanesi kullanılamaz.

import (
	"os"
	"path/filepath"
	"vektordeposu/vektor" // Sonuc
)

const (
	textFile   = "metin.dat"
	vectorFile = "vektor.dat"
)

type DiskDepo struct {
	klasor string

	metBoy int64 // metin.dat boyu
	vekBoy int64 // vektor.dat boyu

	metinF *os.File // metin.dat açık dosya -> mf den gelecek
	vekF   *os.File // vektor.dat açık dosya -> vf den gelecek
}

// AcDiskDepo, klasördeki dosyaları açmakta (yoksa oluşturmakta), kurtarma
// adımlarını uygulamakta ve depoyu kullanıma hazırlamaktadır.
func AcDiskDepo(klasor string) (*DiskDepo, error) {
	if err := os.MkdirAll(klasor, 0o755); err != nil {
		return nil, err
	}
	metinYol := filepath.Join(klasor, textFile)
	vektorYol := filepath.Join(klasor, vectorFile)
	bayrak := os.O_RDWR | os.O_CREATE | os.O_APPEND

	mf, err := os.OpenFile(metinYol, bayrak, 0o644) // çalıştılabilir bir program değilse çalışma yetkisi vermez
	if err != nil {
		return nil, err
	}

	vf, err := os.OpenFile(vektorYol, bayrak, 0o644)
	if err != nil {
		mf.Close() // burda mf kapanmasının sebebi zaten vf açılamadı, açılan mf de kapanıyor
		return nil, err
	}

	mst, err := mf.Stat()
	if err != nil {
		mf.Close()
		vf.Close()
		return nil, err
	}

	vst, err := vf.Stat()
	if err != nil {
		mf.Close()
		vf.Close()
		return nil, err
	}

	return &DiskDepo{
		klasor: klasor,
		metinF: mf,
		vekF:   vf,
		metBoy: mst.Size(),
		vekBoy: vst.Size(),
	}, nil

}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {
	// TODO
	return ErrYapilmadi

}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	// TODO: id → ofset haritasından metin.dat'taki yeri bulunuz (pread kullanılabilir).
	return "", false, ErrYapilmadi
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	// TODO
	return nil, ErrYapilmadi
}

func (d *DiskDepo) Sayi() int {
	// TODO
	return 0
}

func (d *DiskDepo) Kapat() error {
	// TODO: munmap, close
	return nil
}
