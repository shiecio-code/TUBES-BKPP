package main
import "fmt" 
func nama(k int) string {
	switch k {
	case 1:
		return "Super Pel"
	case 2:
		return "Coklat"
	case 3:
		return "Shampo"
	case 4:
		return "Baterai"
	default:
		return "Minyak Telon"
	}
}
func harga(k int) float64 {
	switch k {
	case 1:
		return 15000
	case 2:
		return 12000
	case 3:
		return 20000
	case 4:
		return 10000
	default:
		return 18000
	}
}
func kategori(k int) string {
	switch k {
	case 1:
		return "Kebersihan"
	case 2:
		return "Makanan"
	case 3:
		return "Perawatan"
	case 4:
		return "Elektronik"
	default:
		return "Obat"
	}
}
func diskonKategori(kat string) float64 {
	if kat == "Makanan" {
		return 0.10
	} else if kat == "Perawatan" {
		return 0.08
	} else if kat == "Kebersihan" {
		return 0.05
	} else if kat == "Elektronik" {
		return 0.03
	}
	return 0 
}
func diskonJumlah(q int) float64 {
	if q >= 10 {
		return 0.10
	} else if q >= 5 {
		return 0.05
	}
	return 0
}
func diskonTotal(t float64) float64 {
	if t >= 100000 {
		return 0.05
	} else if t >= 50000 {
		return 0.02
	}
	return 0
}
func diskonMember(s int) float64 {
	switch s {
	case 2:
		return 0.02 
	case 3:
		return 0.05 
	}
	return 0 
}

func main() {
	var status, kode, jumlah, i, bayar int
	var keranjang [6]int 
	var ditemukan, kosong bool
	fmt.Println("=== APLIKASI KASIR MINIMARKET GO ===")
	for {
		fmt.Print("Status pelanggan (1: Non-Member, 2: Silver, 3: Gold): ")
		fmt.Scanf("%d\n", &status)
		if status >= 1 && status <= 3 {
			break
		}
		fmt.Println("Status tidak valid!")
	}
	fmt.Println("\nDAFTAR PRODUK:")
	for i = 1; i <= 5; i++ {
		fmt.Print("0", i, ". ")
		fmt.Println(nama(i), "- Rp", int(harga(i)), "-", kategori(i))
	}
	for {
		fmt.Print("\nKode produk (00 untuk selesai): ")
		fmt.Scanf("%d\n", &kode)
		if kode == 0 {
			break
		}
		ditemukan = kode >= 1 && kode <= 5
		if !ditemukan {
			fmt.Println("Kode tidak ditemukan!")
		} else {
			jumlah = 0
			for jumlah <= 0 { 
				fmt.Print("Jumlah beli: ")
				fmt.Scanf("%d\n", &jumlah)
				if jumlah <= 0 {
					fmt.Println("Jumlah harus lebih dari 0!")
				}
			}
			keranjang[kode] = keranjang[kode] + jumlah
		}
	}
	kosong = true
	for i = 1; i <= 5; i++ {
		if keranjang[i] > 0 {
			kosong = false
		}
	}
	if kosong {
		fmt.Println("Keranjang kosong. Terima kasih!")
		return
	}
	var totalItem, hemat float64
	fmt.Println("\n========== STRUK BELANJA ==========")
	for i = 1; i <= 5; i++ {
		if keranjang[i] > 0 {
			sub := harga(i) * float64(keranjang[i])
			dKat := sub * diskonKategori(kategori(i))
			dJml := (sub - dKat) * diskonJumlah(keranjang[i])
			bersih := sub - dKat - dJml
			totalItem = totalItem + bersih
			hemat = hemat + dKat + dJml
			fmt.Println(nama(i), keranjang[i], "x", int(harga(i)), "=", int(sub))
			fmt.Println("   diskon kategori:", int(dKat), "| diskon jumlah:", int(dJml))
		}
	}
	dTotal := totalItem * diskonTotal(totalItem)
	setelah := totalItem - dTotal
	dMember := setelah * diskonMember(status)
	totalBayar := setelah - dMember
	hemat = hemat + dTotal + dMember
	tagihan := int(totalBayar + 0.5) 
	fmt.Println("Diskon total belanja: Rp", int(dTotal))
	fmt.Println("Diskon member: Rp", int(dMember))
	fmt.Println("-----------------------------------")
	fmt.Println("TOTAL BAYAR: Rp", tagihan)
	fmt.Println("TOTAL HEMAT: Rp", int(hemat))
	for {
		fmt.Print("Uang bayar: Rp")
		fmt.Scanf("%d\n", &bayar)
		if bayar >= tagihan {
			break
		}
		fmt.Println("Uang kurang / tidak valid!")
	}
	kembali := bayar - tagihan
	lembar := kembali / 50000
	sisa := kembali % 50000
	fmt.Println("Kembalian: Rp", kembali, "(", lembar, "lembar 50rb + sisa Rp", sisa, ")")
	fmt.Println("Selesai. Terima kasih!")
}