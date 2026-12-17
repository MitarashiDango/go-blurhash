# go-blurhash

画像の読み込み中に表示するプレースホルダーなどで使用する BlurHash を生成します。

## インストール

```shell
go get github.com/mitarashidango/go-blurhash
```

- Go 1.26.2 以上が必要です。ライブラリー本体は標準パッケージのみを使用します。

## 使い方

- **`image.Image` から生成** — `hash, err := blurhash.EncodeImage(img, 4, 3)`
  - アルファ乗算済みの RGB 値を使い、完全に透明な画素を黒として扱います。
- **RGB のバイト列から生成** — `hash, err := blurhash.Encode(pixels, width, height, 4, 3)`
  - `pixels` には左上から行ごとに R、G、B の順に並べた長さ `width * height * 3` の `[]byte` を渡します。
- 最後の 2 引数で、横と縦の成分数をそれぞれ 1〜9 の範囲で指定します。値が大きいほど画像の細部が反映され、ハッシュは長くなります。

## 呼び出し元で画像を縮小する例

大きな画像を処理する場合、事前に画像を縮小しておくことでエンコード時間を短縮することができます。<br />
次の例では、縦横比を保ちながら長辺を最大 64 ピクセルに縮小します。

```go
import (
	"image"

	"github.com/mitarashidango/go-blurhash"
	"golang.org/x/image/draw"
)

func previewHash(img image.Image) (string, error) {
	const maxSide = 64
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if side := max(w, h); side > maxSide {
		w = max(1, (w*maxSide+side/2)/side)
		h = max(1, (h*maxSide+side/2)/side)
		thumb := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.BiLinear.Scale(thumb, thumb.Bounds(), img, bounds, draw.Src, nil)
		img = thumb
	}
	return blurhash.EncodeImage(img, 4, 3)
}
```

## ライセンス

- [MIT License](LICENSE)
