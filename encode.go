package blurhash

import (
	"fmt"
	"math"
	"strings"
)

// Encode generates a Blurhash string from pixel data.
//
// pixels is a flat array of RGB values in row-major order (length = width * height * 3).
// width and height must both be positive.
// xComponents and yComponents control the level of detail (1-9 each).
func Encode(pixels []byte, width, height, xComponents, yComponents int) (string, error) {
	e := encoder{width, height, xComponents, yComponents}
	if err := e.validate(); err != nil {
		return "", err
	}
	if expected := width * height * 3; len(pixels) != expected {
		return "", fmt.Errorf("pixel data length mismatch: expected %d, got %d", expected, len(pixels))
	}

	return e.encodePacked(pixels, width*3, 3), nil
}

type encoder struct {
	width, height            int
	xComponents, yComponents int
}

func (e encoder) validate() error {
	if e.xComponents < 1 || e.xComponents > 9 || e.yComponents < 1 || e.yComponents > 9 {
		return fmt.Errorf("components must be between 1 and 9, got x=%d y=%d", e.xComponents, e.yComponents)
	}
	if e.width <= 0 || e.height <= 0 {
		return fmt.Errorf("image dimensions must be positive, got width=%d height=%d", e.width, e.height)
	}
	if e.width > math.MaxInt/3/e.height {
		return fmt.Errorf("image dimensions too large: width=%d height=%d", e.width, e.height)
	}
	return nil
}

func fillCosines(cosX []float64, i int) {
	for x := range cosX {
		cosX[x] = math.Cos(math.Pi * float64(i) * float64(x) / float64(len(cosX)))
	}
}

func (e encoder) encodePacked(pixels []byte, stride, pixelSize int) string {
	factors := make([][3]float64, e.xComponents*e.yComponents)
	cosX := make([]float64, e.width)

	for i := range e.xComponents {
		fillCosines(cosX, i)
		for j := range e.yComponents {
			var sum [3]float64
			for y := range e.height {
				cosY := math.Cos(math.Pi * float64(j) * float64(y) / float64(e.height))
				sum = accumulateRow(sum, pixels[y*stride:], pixelSize, cosX, cosY)
			}
			factors[j*e.xComponents+i] = sum
		}
	}
	return e.encodeFactors(factors)
}

func accumulateRow(sum [3]float64, row []byte, pixelSize int, cosX []float64, cosY float64) [3]float64 {
	r, g, b := sum[0], sum[1], sum[2]
	for x, cx := range cosX {
		basis := cx * cosY
		idx := x * pixelSize
		r += basis * sRGBToLinearTable[row[idx]]
		g += basis * sRGBToLinearTable[row[idx+1]]
		b += basis * sRGBToLinearTable[row[idx+2]]
	}
	return [3]float64{r, g, b}
}

func (e encoder) encodeFactors(factors [][3]float64) string {
	pixelCount := float64(e.width * e.height)
	for i := range factors {
		scale := 2.0 / pixelCount
		if i == 0 {
			scale = 1.0 / pixelCount
		}
		for c := range factors[i] {
			factors[i][c] *= scale
		}
	}

	var buf strings.Builder
	buf.Grow(4 + 2*len(factors))

	// Size flag
	sizeFlag := (e.xComponents - 1) + (e.yComponents-1)*9
	buf.WriteString(encodeBase83(sizeFlag, 1))

	// Quantised maximum value
	var maximumValue float64
	if len(factors) > 1 {
		var actualMaximumValue float64
		for _, f := range factors[1:] {
			for _, v := range f {
				if math.Abs(v) > actualMaximumValue {
					actualMaximumValue = math.Abs(v)
				}
			}
		}
		quantisedMaximumValue := int(math.Max(0, math.Min(82, math.Floor(actualMaximumValue*166-0.5))))
		maximumValue = (float64(quantisedMaximumValue) + 1) / 166.0
		buf.WriteString(encodeBase83(quantisedMaximumValue, 1))
	} else {
		maximumValue = 1
		buf.WriteString(encodeBase83(0, 1))
	}

	// DC value
	dc := factors[0]
	buf.WriteString(encodeBase83(encodeDC(dc[0], dc[1], dc[2]), 4))

	// AC values
	for _, f := range factors[1:] {
		buf.WriteString(encodeBase83(encodeAC(f[0], f[1], f[2], maximumValue), 2))
	}

	return buf.String()
}
