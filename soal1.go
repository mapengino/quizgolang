package main

import "fmt"

func rataRata(nilaiKuis [5]float64) float64 {
	var totalNilai float64
	for i := 0; i < 5; i++ {
		totalNilai += nilaiKuis[i]
	}
	return totalNilai / 5
}

func jumlahRemedial(nilaiKuis [5]float64) int {
	var jumlahNilai int
	for i := 0; i < 5; i++ {
		if nilaiKuis[i] < 65 {
			jumlahNilai++
		}
	}
	return jumlahNilai
}

func main() {
	var P float64
	nilaiKuis := [5]float64{70, 55, 80, 60, 90 + P}
	fmt.Printf("Rata-rata nilaiKuis: %.2f\n", rataRata(nilaiKuis))
	fmt.Println("Jumlah mahasiswa remedial:", jumlahRemedial(nilaiKuis))
	for i := 0; i < 5; i++ {
		if nilaiKuis[i] < 65 {
			fmt.Printf("Mahasiswa nomor %d dengan nilai %.2f\n", i+1, nilaiKuis[i])
		}
	}
}
