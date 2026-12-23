package main

import "fmt"

func totalToko(data [3][3]int, toko int) int {
	var total int
	for i := 0; i < 3; i++ {
		total += data[toko][i]
	}
	return total
}

func main() {
	var P int
	penjualan := [3][3]int{{5, 7, 6}, {8, 4, 9}, {3, 10 + P, 5}}
	var terbesar int
	var tokoTerbaik int
	for i := 0; i < 3; i++ {
		total := totalToko(penjualan, i)
		fmt.Println("Toko", i+1)
		fmt.Println("Total Penjualan:", total)
		if total < 20 {
			fmt.Println("Status: Perlu Evaluasi")
		} else {
			fmt.Println("Status: Baik")
		}
		if total > terbesar {
			terbesar = total
			tokoTerbaik = i
		}
	}
	fmt.Println("Toko penerima penghargaan:", tokoTerbaik)
	fmt.Println("Total penjualan:", terbesar)
}
