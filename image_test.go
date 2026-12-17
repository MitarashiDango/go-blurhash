package blurhash

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestEncodeImage_MatchesEncode(t *testing.T) {
	bounds := image.Rect(-3, 2, 2, 6)
	crop := image.Rect(-2, 3, 1, 5)
	rgba := image.NewRGBA(bounds)
	opaque := image.NewNRGBA(bounds)
	gray := image.NewGray(bounds)
	for y := crop.Min.Y; y < crop.Max.Y; y++ {
		for x := crop.Min.X; x < crop.Max.X; x++ {
			v := uint8(50*y + 40*x)
			rgba.SetRGBA(x, y, color.RGBA{R: v, G: 10, B: 11, A: 240})
			opaque.SetNRGBA(x, y, color.NRGBA{R: v, G: 255, B: 11, A: 255})
			gray.SetGray(x, y, color.Gray{Y: v})
		}
	}

	ycbcr := image.NewYCbCr(image.Rect(0, 0, 4, 4), image.YCbCrSubsampleRatio420)
	copy(ycbcr.Y, []byte{0, 1, 2, 3, 4, 80, 90, 100, 8, 110, 120, 130, 12, 13, 14, 15})
	copy(ycbcr.Cb, []byte{127, 150, 180, 200})
	copy(ycbcr.Cr, []byte{140, 129, 105, 85})

	rgba64 := image.NewRGBA64(crop)
	rgba64.SetRGBA64(-2, 3, color.RGBA64{R: 0x1234, G: 0x5678, B: 0x9abc, A: 0xffff})
	negativeAC := image.NewGray(image.Rect(0, 0, 4, 1))
	negativeAC.SetGray(3, 0, color.Gray{Y: 255})

	tests := []struct {
		name         string
		img          image.Image
		xComp, yComp int
	}{
		{"RGBA", rgba.SubImage(crop), 4, 3},
		{"opaque NRGBA", opaque.SubImage(crop), 9, 9},
		{"Gray", gray.SubImage(crop), 1, 1},
		{"negative AC", negativeAC, 2, 1},
		{"YCbCr", ycbcr.SubImage(image.Rect(1, 1, 4, 3)), 4, 3},
		{"RGBA64", rgba64, 3, 4},
		{"generic", struct{ image.Image }{rgba64}, 9, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := tt.img.Bounds()
			var pixels []byte
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					red, green, blue, _ := tt.img.At(x, y).RGBA()
					pixels = append(pixels, byte(red>>8), byte(green>>8), byte(blue>>8))
				}
			}
			want, err := Encode(pixels, r.Dx(), r.Dy(), tt.xComp, tt.yComp)
			if err != nil {
				t.Fatal(err)
			}
			got, err := EncodeImage(tt.img, tt.xComp, tt.yComp)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("EncodeImage() = %q, want %q", got, want)
			}
		})
	}
}

func TestEncodeImage_Alpha(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 1, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 128, B: 64, A: 128})
	img.SetNRGBA(0, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 0})

	want, err := Encode([]byte{128, 64, 32, 0, 0, 0}, 1, 2, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	got, err := EncodeImage(img, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("EncodeImage() = %q, want %q", got, want)
	}
}

func TestEncodeImage_InvalidInput(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	tests := []struct {
		name         string
		img          image.Image
		xComp, yComp int
	}{
		{"nil", nil, 1, 1},
		{"nil pointer", (*image.RGBA)(nil), 1, 1},
		{"empty", &image.RGBA{}, 1, 1},
		{"too large", image.White, 1, 1},
		{"too wide", &image.Gray{Rect: image.Rect(0, 0, math.MaxInt/8, 1)}, 9, 1},
		{"invalid x", img, 0, 1},
		{"invalid y", img, 1, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := EncodeImage(tt.img, tt.xComp, tt.yComp)
			if err == nil || hash != "" {
				t.Errorf("EncodeImage() = %q, %v, want empty hash and an error", hash, err)
			}
		})
	}
}

func BenchmarkEncodeImage(b *testing.B) {
	bounds := image.Rect(0, 0, 4000, 3000)
	benchmark := func(b *testing.B, img image.Image) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := EncodeImage(img, 4, 3); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.Run("RGBA", func(b *testing.B) {
		benchmark(b, image.NewRGBA(bounds))
	})
	b.Run("NRGBA", func(b *testing.B) {
		benchmark(b, image.NewNRGBA(bounds))
	})
	b.Run("YCbCr", func(b *testing.B) {
		benchmark(b, image.NewYCbCr(bounds, image.YCbCrSubsampleRatio420))
	})
	b.Run("Gray", func(b *testing.B) {
		benchmark(b, image.NewGray(bounds))
	})
}
