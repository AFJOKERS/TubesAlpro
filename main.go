package main

import "fmt"

type Resep struct {
	Judul string
	Kategori string
	BahanUtama string
	Bahan [20]string
	JmlBahan int
	Langkah [20]string
	JmlLangkah int
	Durasi int
	Dicari int
}

type arrResep [100]Resep

func tambahResep(data *arrResep, jumlah *int) {
	var i int

	if *jumlah >= 100 {
		fmt.Println("Data penuh.")
		return
	}
	fmt.Println("GUNAKAN _ (UNDERSCORE) SEBAGAI PENGGANTI SPASI")
	fmt.Print("Judul resep: ")
	fmt.Scanln(&data[*jumlah].Judul)

	fmt.Print("Kategori: ")
	fmt.Scanln(&data[*jumlah].Kategori)

	fmt.Print("Bahan utama: ")
	fmt.Scanln(&data[*jumlah].BahanUtama)

	fmt.Print("Estimasi waktu masak (menit): ")
	fmt.Scanln(&data[*jumlah].Durasi)

	fmt.Print("Jumlah bahan: ")
	fmt.Scanln(&data[*jumlah].JmlBahan)

	for i = 0; i < data[*jumlah].JmlBahan; i++ {
		fmt.Print("Bahan ke-", i+1, ": ")
		fmt.Scanln(&data[*jumlah].Bahan[i])
	}

	fmt.Print("Jumlah langkah: ")
	fmt.Scanln(&data[*jumlah].JmlLangkah)

	for i = 0; i < data[*jumlah].JmlLangkah; i++ {
		fmt.Print("Langkah ke-", i+1, ": ")
		fmt.Scanln(&data[*jumlah].Langkah[i])
	}
	*jumlah++
	fmt.Println("Resep berhasil ditambahkan.")
}

func tampilResep(data arrResep, jumlah int) {
	var i, j int

	if jumlah == 0 {
		fmt.Println("Belum ada data resep.")
		return
	}
	for i = 0; i < jumlah; i++ {
		fmt.Println("\nResep ke-", i+1)
		fmt.Println("Judul :", data[i].Judul)
		fmt.Println("Kategori :", data[i].Kategori)
		fmt.Println("Bahan Utama :", data[i].BahanUtama)
		fmt.Println("Durasi :", data[i].Durasi, "menit")
		fmt.Println("Sering dicari :", data[i].Dicari)
		fmt.Println("Bahan :")
		for j = 0; j < data[i].JmlBahan; j++ {
			fmt.Println("-", data[i].Bahan[j])
		}
		fmt.Println("Langkah :")
		for j = 0; j < data[i].JmlLangkah; j++ {
			fmt.Println(j+1, ".", data[i].Langkah[j])
		}
	}
}

func ubahResep(data *arrResep, jumlah int) {
	var judul string
	var i int

	fmt.Print("Masukkan judul resep yang ingin diubah: ")
	fmt.Scanln(&judul)
	for i = 0; i < jumlah; i++ {
		if data[i].Judul == judul {
			fmt.Print("Judul baru: ")
			fmt.Scanln(&data[i].Judul)

			fmt.Print("Kategori baru: ")
			fmt.Scanln(&data[i].Kategori)

			fmt.Print("Bahan utama baru: ")
			fmt.Scanln(&data[i].BahanUtama)

			fmt.Print("Durasi baru: ")
			fmt.Scanln(&data[i].Durasi)
			fmt.Println("Resep berhasil diubah.")
			return
		}
	}
	fmt.Println("Resep tidak ditemukan.")
}

func hapusResep(data *arrResep, jumlah *int) {
	var judul string
	var i, j int

	fmt.Print("Masukkan judul resep yang ingin dihapus: ")
	fmt.Scanln(&judul)
	for i = 0; i < *jumlah; i++ {
		if data[i].Judul == judul {
			for j = i; j < *jumlah-1; j++ {
				data[j] = data[j+1]
			}
			*jumlah--
			fmt.Println("Resep berhasil dihapus.")
			return
		}
	}
	fmt.Println("Resep tidak ditemukan.")
}

func sequentialSearch(data *arrResep, jumlah int) {
	var bahan string
	var ketemu bool
	var i int

	fmt.Print("Masukkan bahan utama yang dicari: ")
	fmt.Scanln(&bahan)
	ketemu = false
	for i = 0; i < jumlah; i++ {
		if data[i].BahanUtama == bahan {
			fmt.Println("Ditemukan:", data[i].Judul)
			data[i].Dicari++
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Println("Resep tidak ditemukan.")
	}
}

func urutBahanUtama(data *arrResep, jumlah int) {
	var i, j int
	var temp Resep

	for i = 1; i < jumlah; i++ {
		temp = data[i]
		j = i - 1
		for j >= 0 && data[j].BahanUtama > temp.BahanUtama {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = temp
	}
}

func binarySearch(data *arrResep, jumlah int) {
	var bahan string
	var kiri, kanan, tengah, i int
	var ketemu bool

	if jumlah == 0 {
		fmt.Println("Belum ada data.")
		return
	}
	urutBahanUtama(data, jumlah)
	fmt.Print("Masukkan bahan utama yang dicari: ")
	fmt.Scanln(&bahan)

	kiri = 0
	kanan = jumlah - 1
	ketemu = false

	for kiri <= kanan {
		tengah = (kiri + kanan) / 2
		if data[tengah].BahanUtama == bahan {
			fmt.Println("Ditemukan:", data[tengah].Judul)
			data[tengah].Dicari++
			ketemu = true
			i = tengah - 1
			for i >= 0 && data[i].BahanUtama == bahan {
				fmt.Println("Ditemukan:", data[i].Judul)
				data[i].Dicari++
				i--
			}
			i = tengah + 1
			for i < jumlah && data[i].BahanUtama == bahan {
				fmt.Println("Ditemukan:", data[i].Judul)
				data[i].Dicari++
				i++
			}
			return
		} else if data[tengah].BahanUtama < bahan {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	if !ketemu {
		fmt.Println("Resep tidak ditemukan.")
	}
}

func selectionSortDurasi(data *arrResep, jumlah int) {
	var i, j, min int

	for i = 0; i < jumlah-1; i++ {
		min = i
		for j = i + 1; j < jumlah; j++ {
			if data[j].Durasi < data[min].Durasi {
				min = j
			}
		}
		data[i], data[min] = data[min], data[i]
	}
	fmt.Println("Data berhasil diurutkan berdasarkan durasi.")
}

func insertionSortJudul(data *arrResep, jumlah int) {
	var i, j int
	var temp Resep

	for i = 1; i < jumlah; i++ {
		temp = data[i]
		j = i - 1
		for j >= 0 && data[j].Judul > temp.Judul {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = temp
	}
	fmt.Println("Data berhasil diurutkan berdasarkan judul.")
}

func statistik(data arrResep, jumlah int) {
	var kategori [100]string
	var total [100]int
	var i, j, idx, max, jmlKategori int

	for i = 0; i < jumlah; i++ {
		idx = -1

		for j = 0; j < jmlKategori; j++ {
			if kategori[j] == data[i].Kategori {
				idx = j
			}
		}

		if idx == -1 {
			kategori[jmlKategori] = data[i].Kategori
			total[jmlKategori] = 1
			jmlKategori++
		} else {
			total[idx]++
		}
	}

	fmt.Println("\nStatistik jumlah resep per kategori:")
	for i = 0; i < jmlKategori; i++ {
		fmt.Println(kategori[i], ":", total[i])
	}

	fmt.Println("\nMenu paling sering dicari:")
	max = -1
	for i = 0; i < jumlah; i++ {
		if data[i].Dicari > max {
			max = data[i].Dicari
		}
	}
	for i = 0; i < jumlah; i++ {
		if data[i].Dicari == max && max > 0 {
			fmt.Println(data[i].Judul, "-", data[i].Dicari, "kali")
		}
	}
	if max == 0 {
		fmt.Println("Belum ada resep yang dicari.")
	}
}

func menu(data *arrResep, jumlah *int) {
	var pilih, opsi int

	for pilih != 9 {
		fmt.Println("\n=== Aplikasi ResepKu ===")
		fmt.Println("1. Tambah Resep")
		fmt.Println("2. Tampilkan Resep")
		fmt.Println("3. Ubah Resep")
		fmt.Println("4. Hapus Resep")
		fmt.Println("5. Cari Resep Sequential Search")
		fmt.Println("6. Cari Resep Binary Search")
		fmt.Println("7. Urutkan Resep")
		fmt.Println("8. Statistik")
		fmt.Println("9. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scanln(&pilih)

		if pilih == 1 {
			tambahResep(data, jumlah)
		} else if pilih == 2 {
			tampilResep(*data, *jumlah)
		} else if pilih == 3 {
			ubahResep(data, *jumlah)
		} else if pilih == 4 {
			hapusResep(data, jumlah)
		} else if pilih == 5 {
			sequentialSearch(data, *jumlah)
		} else if pilih == 6 {
			binarySearch(data, *jumlah)
		} else if pilih == 7 {
			fmt.Println("1. Selection Sort berdasarkan durasi")
			fmt.Println("2. Insertion Sort berdasarkan judul")
			fmt.Print("Pilih : ")
			fmt.Scanln(&opsi)
			if opsi == 1 {
				selectionSortDurasi(data, *jumlah)
			} else if opsi == 2 {
				insertionSortJudul(data, *jumlah)
			}
		} else if pilih == 8 {
			statistik(*data, *jumlah)
		} else if pilih == 9 {
			fmt.Println("Program selesai.")
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func initDummyData(data *arrResep, jumlah *int) {
	// resep 1 nasi goreng
	data[0].Judul = "Nasi_Goreng"
	data[0].Kategori = "Makanan_Utama"
	data[0].BahanUtama = "Nasi"
	data[0].Durasi = 15
	data[0].JmlBahan = 5
	data[0].JmlLangkah = 4
	data[0].Bahan[0] = "Nasi_putih_2_piring"
	data[0].Bahan[1] = "Telur_2_butir"
	data[0].Bahan[2] = "Bawang_merah_4_siung"
	data[0].Bahan[3] = "Bawang_putih_3_siung"
	data[0].Bahan[4] = "Kecap_manis_2_sdm"
	data[0].Langkah[0] = "Tumis_bawang_hingga_harum"
	data[0].Langkah[1] = "Masukkan_telur_lalu_orak-arik"
	data[0].Langkah[2] = "Tambahkan_nasi_dan_kecap"
	data[0].Langkah[3] = "Aduk_rata_dan_sajikan"

	// resep 2 soto ayam
	data[1].Judul = "Soto_Ayam"
	data[1].Kategori = "Makanan_Utama"
	data[1].BahanUtama = "Ayam"
	data[1].Durasi = 45
	data[1].JmlBahan = 6
	data[1].JmlLangkah = 4
	data[1].Bahan[0] = "Ayam_500_gram"
	data[1].Bahan[1] = "Kunyit_3_cm"
	data[1].Bahan[2] = "Serai_2_batang"
	data[1].Bahan[3] = "Daun_jeruk_5_lembar"
	data[1].Bahan[4] = "Bihun_100_gram"
	data[1].Bahan[5] = "Tauge_secukupnya"
	data[1].Langkah[0] = "Rebus_ayam_hingga_matang"
	data[1].Langkah[1] = "Tumis_bumbu_halus_dan_rempah"
	data[1].Langkah[2] = "Masukkan_ke_kuah_dan_masak"
	data[1].Langkah[3] = "Sajikan_dengan_bihun_dan_tauge"

	// resep 3 rendang
	data[2].Judul = "Rendang_Daging"
	data[2].Kategori = "Makanan_Utama"
	data[2].BahanUtama = "Daging_Sapi"
	data[2].Durasi = 120
	data[2].JmlBahan = 6
	data[2].JmlLangkah = 4
	data[2].Bahan[0] = "Daging_sapi_1_kg"
	data[2].Bahan[1] = "Santan_kelapa_1_liter"
	data[2].Bahan[2] = "Cabai_merah_15_buah"
	data[2].Bahan[3] = "Bawang_merah_10_siung"
	data[2].Bahan[4] = "Serai_3_batang"
	data[2].Bahan[5] = "Daun_kunyit_2_lembar"
	data[2].Langkah[0] = "Haluskan_bumbu_dan_tumis"
	data[2].Langkah[1] = "Masukkan_daging_dan_santan"
	data[2].Langkah[2] = "Masak_hingga_kuah_menyusut"
	data[2].Langkah[3] = "Aduk_terus_hingga_kering_kehitaman"

	// resep 4 es teh manis
	data[3].Judul = "Es_Teh_Manis"
	data[3].Kategori = "Minuman"
	data[3].BahanUtama = "Teh"
	data[3].Durasi = 5
	data[3].JmlBahan = 3
	data[3].JmlLangkah = 3
	data[3].Bahan[0] = "Teh_celup_1_kantong"
	data[3].Bahan[1] = "Gula_pasir_3_sdm"
	data[3].Bahan[2] = "Es_batu_secukupnya"
	data[3].Langkah[0] = "Seduh_teh_dengan_air_panas"
	data[3].Langkah[1] = "Tambahkan_gula_dan_aduk_rata"
	data[3].Langkah[2] = "Masukkan_es_batu_dan_sajikan"

	// resep 5 pisang goreng
	data[4].Judul = "Pisang_Goreng"
	data[4].Kategori = "Cemilan"
	data[4].BahanUtama = "Pisang"
	data[4].Durasi = 15
	data[4].JmlBahan = 4
	data[4].JmlLangkah = 3
	data[4].Bahan[0] = "Pisang_raja_6_buah"
	data[4].Bahan[1] = "Tepung_terigu_150_gram"
	data[4].Bahan[2] = "Gula_pasir_3_sdm"
	data[4].Bahan[3] = "Minyak_goreng_secukupnya"
	data[4].Langkah[0] = "Buat_adonan_tepung_dan_gula"
	data[4].Langkah[1] = "Celupkan_pisang_ke_adonan"
	data[4].Langkah[2] = "Goreng_hingga_keemasan"

	// resep 6 sayur bayam
	data[5].Judul = "Sayur_Bayam"
	data[5].Kategori = "Sayuran"
	data[5].BahanUtama = "Bayam"
	data[5].Durasi = 10
	data[5].JmlBahan = 4
	data[5].JmlLangkah = 3
	data[5].Bahan[0] = "Bayam_2_ikat"
	data[5].Bahan[1] = "Jagung_manis_1_buah"
	data[5].Bahan[2] = "Bawang_merah_4_siung"
	data[5].Bahan[3] = "Garam_secukupnya"
	data[5].Langkah[0] = "Rebus_air_dan_masukkan_jagung"
	data[5].Langkah[1] = "Tambahkan_bayam_dan_bumbu"
	data[5].Langkah[2] = "Masak_sebentar_dan_sajikan"

	*jumlah = 6
}

func main() {
	var data arrResep
	var jumlah int

	initDummyData(&data, &jumlah)
	menu(&data, &jumlah)
}