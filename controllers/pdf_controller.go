package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"rentcar-backend/config"
	"rentcar-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
)

func GenerateRentalReceipt(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	role, _ := c.Get("role")

	var rental models.Rental
	query := config.DB.Preload("User").Preload("Car").Where("id = ?", id)

	if role != "admin" {
		query = query.Where("user_id = ?", userID)
	}

	if result := query.First(&rental); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data sewa tidak ditemukan.",
		})
		return
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFillColor(41, 128, 185)
	pdf.Rect(0, 0, 210, 40, "F")

	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 24)
	pdf.SetXY(10, 8)
	pdf.Cell(190, 12, "RENTCAR - RESI PENYEWAAN MOBIL")

	pdf.SetFont("Arial", "", 11)
	pdf.SetXY(10, 22)
	pdf.Cell(190, 8, "Jl. Contoh No. 123, Jakarta | Telp: 021-1234567 | info@rentcar.com")

	pdf.SetTextColor(0, 0, 0)

	pdf.SetFillColor(236, 240, 241)
	pdf.Rect(10, 48, 190, 8, "F")
	pdf.SetFont("Arial", "B", 12)
	pdf.SetXY(10, 48)
	pdf.Cell(190, 8, "  INFORMASI TRANSAKSI")

	pdf.SetFont("Arial", "", 11)
	pdf.SetXY(10, 60)

	receiptNo := fmt.Sprintf("RC-%04d-%s", rental.ID, rental.CreatedAt.Format("20060102"))
	printRow(pdf, "No. Resi", receiptNo, 60)
	printRow(pdf, "Tanggal Transaksi", rental.CreatedAt.Format("02 January 2006, 15:04 WIB"), 68)
	printRow(pdf, "Status", getStatusLabel(rental.Status), 76)

	pdf.SetFillColor(236, 240, 241)
	pdf.Rect(10, 90, 190, 8, "F")
	pdf.SetFont("Arial", "B", 12)
	pdf.SetXY(10, 90)
	pdf.Cell(190, 8, "  DATA PENYEWA")

	pdf.SetFont("Arial", "", 11)
	printRow(pdf, "Nama", rental.User.Name, 102)
	printRow(pdf, "Email", rental.User.Email, 110)
	printRow(pdf, "Telepon", rental.User.Phone, 118)

	pdf.SetFillColor(236, 240, 241)
	pdf.Rect(10, 132, 190, 8, "F")
	pdf.SetFont("Arial", "B", 12)
	pdf.SetXY(10, 132)
	pdf.Cell(190, 8, "  DETAIL MOBIL")

	pdf.SetFont("Arial", "", 11)
	printRow(pdf, "Nama Mobil", rental.Car.Name, 144)
	printRow(pdf, "Merek", rental.Car.Brand, 152)
	printRow(pdf, "Plat Nomor", rental.Car.LicensePlate, 160)
	printRow(pdf, "Transmisi", rental.Car.Transmission, 168)

	pdf.SetFillColor(236, 240, 241)
	pdf.Rect(10, 182, 190, 8, "F")
	pdf.SetFont("Arial", "B", 12)
	pdf.SetXY(10, 182)
	pdf.Cell(190, 8, "  DETAIL PENYEWAAN")

	pdf.SetFont("Arial", "", 11)
	printRow(pdf, "Tanggal Mulai", rental.StartDate.Format("02 January 2006"), 194)
	printRow(pdf, "Tanggal Selesai", rental.EndDate.Format("02 January 2006"), 202)
	printRow(pdf, "Durasi", strconv.Itoa(rental.TotalDays)+" hari", 210)
	printRow(pdf, "Harga per Hari", formatRupiah(rental.Car.PricePerDay), 218)

	if rental.Notes != "" {
		printRow(pdf, "Catatan", rental.Notes, 226)
	}

	pdf.SetFillColor(41, 128, 185)
	pdf.Rect(10, 240, 190, 18, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 14)
	pdf.SetXY(10, 243)
	pdf.Cell(95, 10, "  TOTAL PEMBAYARAN")
	pdf.SetFont("Arial", "B", 16)
	pdf.SetXY(105, 243)
	pdf.Cell(95, 10, formatRupiah(rental.TotalPrice))

	pdf.SetTextColor(100, 100, 100)
	pdf.SetFont("Arial", "I", 9)
	pdf.SetXY(10, 270)
	pdf.Cell(190, 6, "Dokumen ini digenerate secara otomatis pada "+time.Now().Format("02 January 2006, 15:04 WIB"))
	pdf.SetXY(10, 276)
	pdf.Cell(190, 6, "Terima kasih telah menggunakan layanan RentCar. Hubungi kami jika ada pertanyaan.")

	filename := fmt.Sprintf("resi-sewa-%d.pdf", rental.ID)

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename="+filename)

	if err := pdf.Output(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat PDF.",
		})
		return
	}
}

func printRow(pdf *gofpdf.Fpdf, label, value string, y float64) {
	pdf.SetXY(15, y)
	pdf.SetFont("Arial", "B", 11)
	pdf.Cell(55, 7, label)
	pdf.SetFont("Arial", "", 11)
	pdf.Cell(5, 7, ":")
	pdf.Cell(125, 7, value)
}

func formatRupiah(amount float64) string {
	return fmt.Sprintf("Rp %s", formatNumber(int64(amount)))
}

func formatNumber(n int64) string {
	str := strconv.FormatInt(n, 10)
	result := ""
	for i, ch := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			result += "."
		}
		result += string(ch)
	}
	return result
}

func getStatusLabel(status string) string {
	labels := map[string]string{
		"pending":   "Menunggu Konfirmasi",
		"confirmed": "Dikonfirmasi",
		"ongoing":   "Sedang Berjalan",
		"completed": "Selesai",
		"cancelled": "Dibatalkan",
	}
	if label, ok := labels[status]; ok {
		return label
	}
	return status
}
