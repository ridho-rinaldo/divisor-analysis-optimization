package main

import (
	"fmt"
	"math"
)

// CountDivisors menghitung jumlah divisor dari suatu angka n
func CountDivisors(n int64) int64 {
	if n <= 0 {
		return 0
	}

	var count int64 = 0
	sqrtN := int64(math.Sqrt(float64(n)))

	for i := int64(1); i <= sqrtN; i++ {
		if n%i == 0 {
			if i == n/i {
				// Perfect square case (akar dihitung sekali)
				count += 1
			} else {
				// Pasangan divisor (i dan n/i)
				count += 2
			}
		}
	}

	return count
}

// CountSpecialNumbers menghitung jumlah angka
// antara 1 sampai N yang memiliki jumlah divisor genap
func CountSpecialNumbers(n int64) int64 {
	if n <= 0 {
		return 0
	}

	perfectSquares := int64(math.Floor(math.Sqrt(float64(n))))
	return n - perfectSquares
}

func main() {
	var n int64

	fmt.Print("Masukkan nilai N: ")
	fmt.Scan(&n)

	fmt.Printf("\nJumlah divisor dari angka %d adalah\t\t: %d\n", n, CountDivisors(n))

	special := CountSpecialNumbers(n)
	fmt.Printf("\nJumlah special numbers antara 1 sampai %d adalah\t: %d\n", n, special)
}
