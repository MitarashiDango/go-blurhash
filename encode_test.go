package blurhash

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

func TestEncode_KnownHash(t *testing.T) {
	gradient := make([]byte, 8*8*3)
	for i := range gradient {
		gradient[i] = byte(i)
	}
	colors := []byte{
		255, 0, 0, 0, 255, 0,
		0, 0, 255, 10, 11, 12,
		128, 64, 32, 255, 255, 255,
	}

	tests := []struct {
		name          string
		pixels        []byte
		width, height int
		xComp, yComp  int
		want          string
	}{
		{"single pixel", []byte{0, 0, 0}, 1, 1, 1, 1, "000000"},
		{"red", bytes.Repeat([]byte{255, 0, 0}, 4), 2, 2, 1, 1, "00TI:j"},
		{"white", bytes.Repeat([]byte{255}, 4*4*3), 4, 4, 4, 3, "L~TSUA~qfQ~q~q%MfQ%MfQfQfQfQ"},
		{"negative AC", []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 255}, 4, 1, 2, 1, "1wF$Y700"},
		{"portrait", colors, 2, 3, 2, 3, "J+I=43}1%Z[{%S[,"},
		{"landscape", colors, 3, 2, 3, 2, "BuI=43=9*K~q}${1"},
		{"gradient/1x1", gradient, 8, 8, 1, 1, "00C?v2"},
		{"gradient/2x2", gradient, 8, 8, 2, 2, "ARC?v2t700WB"},
		{"gradient/4x3", gradient, 8, 8, 4, 3, "LRC?v2t7WBxu00WBj[RjWBj[j[ay"},
		{"gradient/9x9", gradient, 8, 8, 9, 9,
			"|RC?v2t7WBxuWBxuWBxvWB00WBj[Rjj[Rjj[Rjj[WBj[j[ayj[ayj[ayj[x]j[ayofayofayofay" +
				"IUayj[WBj[WBj[WBj[%Mj[ayofayofayofayIAayj[WBj[WBj[WBj[-;j[ayofayofayofayD%axj[WBj[WBj[WBj["},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Encode(tt.pixels, tt.width, tt.height, tt.xComp, tt.yComp)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("Encode() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEncode_InvalidComponents(t *testing.T) {
	pixels := make([]byte, 3)
	_, err := Encode(pixels, 1, 1, 0, 1)
	if err == nil {
		t.Fatal("expected error for invalid components")
	}

	_, err = Encode(pixels, 1, 1, 10, 1)
	if err == nil {
		t.Fatal("expected error for invalid components")
	}
}

func TestEncode_InvalidDimensions(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		pixels        []byte
	}{
		{"zero width", 0, 1, nil},
		{"zero height", 1, 0, nil},
		{"negative width", -1, 1, nil},
		{"negative height", 1, -1, nil},
		{"both negative", -1, -1, []byte{0, 0, 0}},
		{"pixel count overflow", 4, math.MaxInt/2 + 1, nil},
		{"byte count overflow", 2, math.MaxInt/3 + 1, []byte{0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := Encode(tt.pixels, tt.width, tt.height, 1, 1)
			if err == nil || hash != "" {
				t.Errorf("Encode() = %q, %v, want empty hash and an error", hash, err)
			}
		})
	}
}

func TestEncode_PixelLengthMismatch(t *testing.T) {
	pixels := make([]byte, 5) // wrong size for 2x2
	_, err := Encode(pixels, 2, 2, 1, 1)
	if err == nil {
		t.Fatal("expected error for pixel length mismatch")
	}
}

func BenchmarkEncode(b *testing.B) {
	sizes := []struct {
		width, height int
	}{
		{32, 24},
		{640, 480},
		{1920, 1080},
		{4000, 3000},
	}
	for _, size := range sizes {
		b.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(b *testing.B) {
			pixels := make([]byte, size.width*size.height*3)
			rng := rand.New(rand.NewPCG(17, 93))
			for i := range pixels {
				pixels[i] = byte(rng.Uint32())
			}

			b.ReportAllocs()
			for b.Loop() {
				if _, err := Encode(pixels, size.width, size.height, 4, 3); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
