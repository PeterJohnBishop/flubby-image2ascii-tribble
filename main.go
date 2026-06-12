package main

import (
	"fmt"
	_ "image/jpeg"
	_ "image/png"

	"github.com/qeesung/image2ascii/convert"
)

func main() {

	imagePath := "/home/peterjbishop/Pictures/oliver.jpg"
	convertOptions := convert.DefaultOptions
	convertOptions.FixedWidth = 200
	convertOptions.FixedHeight = 80
	convertOptions.Ratio = 0.5

	converter := convert.NewImageConverter()
	fmt.Print(converter.ImageFile2ASCIIString(imagePath, &convertOptions))
}
