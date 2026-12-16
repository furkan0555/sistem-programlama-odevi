package dugum

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestDiskYuzKayit(t *testing.T) {
	klasor := t.TempDir()

	d, err := AcDiskDepo(klasor)
	if err != nil {
		t.Fatalf("depo açilamadi: %v", err)
	}
	defer d.Kapat()

	vek := make([]byte, 1536)
	var beklenenmetinboyu int64

	for i := 1; i <= 100; i++ {
		metin := fmt.Sprintf("kayit-%d", i)

		if err := d.Kaydet(uint64(i), metin, vek); err != nil {
			t.Fatalf("kaydet(%d): %v", i, err)
		}

		beklenenmetinboyu += int64(16 + len(metin))

	}

	sayi := d.Sayi()
	if sayi != 100 {
		t.Fatalf("Sayi: beklenen 100, gelen %d", sayi)
	}

	st, err := os.Stat(filepath.Join(klasor, textFile))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	gercekMetinBoyu := st.Size() // int64

	if gercekMetinBoyu != beklenenmetinboyu {
		t.Errorf("metin.dat: beklenen %d, gelen %d", beklenenmetinboyu, gercekMetinBoyu)

	}

	deneme_metin_1 := fmt.Sprintf("deneme-kayit: %d", 1)
	if err := d.Kaydet(uint64(1), deneme_metin_1, vek); err != nil {
		t.Fatalf("aynı id (1) tekrar kaydedilince nil dönmeliydi, gelen: %v", err)
	}

	deneme_vek := make([]byte, 1000) // normalde 1536
	deneme_metin_2 := fmt.Sprintf("deneme-kayit: %d", 101)
	if err := d.Kaydet(uint64(101), deneme_metin_2, deneme_vek); err == nil {
		t.Errorf("1000 baytlık (yanlış boyutlu) vektör kabul edildi, hata dönmeliydi")
	}

	for i := 1; i <= 100; i++ {
		beklenen := fmt.Sprintf("kayit-%d", i)

		gelen, bulundu, err := d.Getir(uint64(i))
		if err != nil {
			t.Fatalf("Getir(%d): %v", i, err)
		}
		if !bulundu {
			t.Errorf("Getir(%d): kayıt bulunamadı", i)
			continue
		}
		if gelen != beklenen {
			t.Errorf("Getir(%d): beklenen %q, gelen %q", i, beklenen, gelen)
		}
	}

	vt, err := os.Stat(filepath.Join(klasor, vectorFile))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}

	gercekvektorboyu := vt.Size()

	if gercekvektorboyu != 100*1544 {
		t.Errorf("vektor.dat: beklenen %d, gelen %d", 100*1544, gercekvektorboyu)
	}

}
