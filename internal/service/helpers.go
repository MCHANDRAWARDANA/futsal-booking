//Fungsi pembantu kecil — validasi nomor/tanggal, format rupiah, konversi waktu, dll.
package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Mengubah string menjadi huruf kecil dan menghapus spasi di awal/akhir
func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// Mengecek apakah string mengandung angka
func containsDigit(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// Validasi nomor telepon
// Hanya boleh angka dan panjang 10–15 digit
func validPhone(phone string) bool {
	phone = strings.TrimSpace(phone)

	// Jika kosong -> tidak valid
	if phone == "" {
		return false
	}

	// Cek semua karakter harus angka
	for _, r := range phone {
		if !unicode.IsDigit(r) {
			return false
		}
	}

	// Panjang nomor minimal 10 dan maksimal 15
	return len(phone) >= 10 && len(phone) <= 15
}

// Mengubah string tanggal menjadi tipe time.Time
// Format wajib: YYYY-MM-DD
func parseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", strings.TrimSpace(dateStr))
}

// Mengambil format bulan dari tanggal
// Contoh: 2026-06-02 -> 2026-06
func monthKey(dateStr string) (string, error) {
	t, err := parseDate(dateStr)
	if err != nil {
		return "", err
	}

	return t.Format("2006-01"), nil
}

// Validasi jam operasional lapangan
// Jam hanya boleh antara 08.00 - 21.00
func isValidHour(hour int) bool {
	return hour >= 8 && hour <= 21
}

// Mengambil timestamp waktu saat ini
// Format: YYYY-MM-DDTHH:MM:SS
func currentTimestamp() string {
	return time.Now().Format("2006-01-02T15:04:05")
}

// Mengubah angka menjadi format Rupiah
// Contoh: 1500000 -> Rp1.500.000
func rupiah(n int) string {
	neg := n < 0

	// Jika angka negatif
	if neg {
		n = -n
	}

	parts := []string{}

	// Memecah angka per 3 digit
	for {
		if n < 1000 {
			parts = append([]string{strconv.Itoa(n)}, parts...)
			break
		}

		rem := n % 1000
		parts = append([]string{fmt.Sprintf("%03d", rem)}, parts...)
		n /= 1000
	}

	// Menggabungkan dengan tanda titik
	res := strings.Join(parts, ".")

	// Tambahkan tanda negatif jika perlu
	if neg {
		res = "-" + res
	}

	return "Rp" + res
}

// Membuat list jam berdasarkan jam mulai dan durasi
// Contoh: startHour=8, duration=3
// Hasil: [8, 9, 10]
func inclusiveHours(startHour, duration int) []int {
	res := make([]int, 0, duration)

	for i := 0; i < duration; i++ {
		res = append(res, startHour+i)
	}

	return res
}