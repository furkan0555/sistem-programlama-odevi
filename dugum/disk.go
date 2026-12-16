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
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"sync"
	"vektordeposu/vektor" // Sonuc
)

const (
	textFile   = "metin.dat"
	vectorFile = "vektor.dat"
)

type DiskDepo struct {
	klasor string

	mu sync.Mutex // aynı anda tek kaydet çalışması için

	metBoy int64 // metin.dat boyu
	vekBoy int64 // vektor.dat boyu

	metinF *os.File // metin.dat açık dosya -> mf den gelecek
	vekF   *os.File // vektor.dat açık dosya -> vf den gelecek

	ofset map[uint64]int64 // id-> kayın metin.dat taki başlangıç ofseti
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
		ofset:  make(map[uint64]int64),
	}, nil

}

func (d *DiskDepo) Kaydet(id uint64, metin string, v []byte) error {

	if len(v) != 1536 {
		return fmt.Errorf("beklenen boyut 1536, gelen: %d", len(v)) // bayt doğru sayıda değilse hata vermesi için
	}

	vek_kayit := make([]byte, 1544)
	binary.LittleEndian.PutUint64(vek_kayit, id) // id yi ilk 8 bayta koyduk
	copy(vek_kayit[8:], v)                       // burda : kullanmamızın sebebi istenen byte dan sonrasını göstermek

	met_byte := len(metin)
	met_kayit := make([]byte, 16+met_byte) // 16 + met_byte
	crc := crc32.ChecksumIEEE([]byte(metin))
	binary.LittleEndian.PutUint64(met_kayit[0:], id)               // 0-7 arası id
	binary.LittleEndian.PutUint32(met_kayit[8:], uint32(met_byte)) // uint32 çünkü 4 bayt
	binary.LittleEndian.PutUint32(met_kayit[12:], crc)             // crc zaten 4 bayt dönüşüme gerek yok
	copy(met_kayit[16:], metin)

	d.mu.Lock()
	defer d.mu.Unlock()

	if _, var_ := d.ofset[id]; var_ {
		return nil
	}

	if _, err := d.metinF.Write(met_kayit); err != nil {
		return err
	}

	if err := d.metinF.Sync(); err != nil {
		return err
	}

	if _, err := d.vekF.Write(vek_kayit); err != nil {
		return err
	}

	if err := d.vekF.Sync(); err != nil {
		return err
	}

	d.ofset[id] = d.metBoy
	d.metBoy += int64(len(met_kayit)) // başarılı kayıttan sonra güncelleme
	d.vekBoy += int64(len(vek_kayit))

	return nil
}

func (d *DiskDepo) Getir(id uint64) (string, bool, error) {
	d.mu.Lock()
	o, var_ := d.ofset[id]
	d.mu.Unlock()
	if !var_ {
		return "", false, nil
	}

	bas := make([]byte, 16)
	_, err := d.metinF.ReadAt(bas, o)
	if err != nil {
		return "", false, err
	}

	uzunluk := binary.LittleEndian.Uint32(bas[8:])
	crc := binary.LittleEndian.Uint32(bas[12:])

	slice := make([]byte, uzunluk)
	_, err = d.metinF.ReadAt(slice, o+16)
	if err != nil {
		return "", false, err
	}

	if crc32.ChecksumIEEE(slice) != crc {
		return "", false, fmt.Errorf("metin.dat: id %d için CRC uyuşmuyor (kayıt bozuk)", id)
	}

	return string(slice), true, nil
}

func (d *DiskDepo) Ara(sorgu []float32, k int) ([]vektor.Sonuc, error) {
	// TODO
	return nil, ErrYapilmadi
}

func (d *DiskDepo) Sayi() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.ofset)
}

func (d *DiskDepo) Kapat() error {
	// TODO: munmap, close

	d.metinF.Close()
	d.vekF.Close()
	return nil
}
