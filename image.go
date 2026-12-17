package blurhash

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"reflect"
)

// EncodeImage generates a BlurHash from a non-nil image with non-empty bounds.
// It uses the high 8 bits of each alpha-premultiplied RGB channel returned by
// color.Color.RGBA, so fully transparent pixels are black.
// As in [Encode], xComponents and yComponents must each be between 1 and 9.
func EncodeImage(img image.Image, xComponents, yComponents int) (string, error) {
	if v := reflect.ValueOf(img); img == nil || (v.Kind() == reflect.Pointer && v.IsNil()) {
		return "", fmt.Errorf("image must not be nil")
	}
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	e := encoder{width, height, xComponents, yComponents}
	if err := e.validate(); err != nil {
		return "", err
	}
	if width > math.MaxInt/8/xComponents {
		return "", fmt.Errorf("image too wide for %d horizontal components: width=%d", xComponents, width)
	}

	switch src := img.(type) {
	case *image.RGBA:
		return e.encodePacked(src.Pix, src.Stride, 4), nil
	case *image.NRGBA:
		if src.Opaque() {
			return e.encodePacked(src.Pix, src.Stride, 4), nil
		}
	}

	// Convert each row only once while preserving Encode's summation order for each factor.
	factors := make([][3]float64, xComponents*yComponents)
	cosX := make([]float64, width*xComponents)
	for i := range xComponents {
		fillCosines(cosX[i*width:(i+1)*width], i)
	}
	row := image.NewRGBA(image.Rect(0, 0, width, 1))
	for y := range height {
		draw.Draw(row, row.Bounds(), img, image.Pt(bounds.Min.X, bounds.Min.Y+y), draw.Src)
		for j := range yComponents {
			cosY := math.Cos(math.Pi * float64(j) * float64(y) / float64(height))
			for i := range xComponents {
				k := j*xComponents + i
				factors[k] = accumulateRow(factors[k], row.Pix, 4, cosX[i*width:(i+1)*width], cosY)
			}
		}
	}
	return e.encodeFactors(factors), nil
}
