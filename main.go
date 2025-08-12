package main

import (
	"fmt"

	"github.com/skip2/go-qrcode"
)

func main() {
	// QR kodu oluşturmak için veriyi belirtin
	data := "https://www.yasinyumrutas.com/collections/"

	// QR kodunu oluşturun
	qrCode, err := qrcode.New(data, qrcode.Medium)
	if err != nil {
		fmt.Println("QR kodu oluşturma hatası:", err)
		return
	}

	// QR kodunu terminalde görüntüle
	fmt.Println(qrCode.ToSmallString(false))
}
