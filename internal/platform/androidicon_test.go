package platform

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// opaqueBounds は、不透明度が threshold 以上の画素を囲む四角（px）を返す。
func opaqueBounds(img image.Image, threshold uint32) image.Rectangle {
	b := img.Bounds()
	out := image.Rectangle{Min: b.Max, Max: b.Min}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a>>8 >= threshold {
				out.Min.X, out.Min.Y = min(out.Min.X, x), min(out.Min.Y, y)
				out.Max.X, out.Max.Y = max(out.Max.X, x+1), max(out.Max.Y, y+1)
			}
		}
	}
	return out
}

// Android のアダプティブアイコンは 108dp のキャンバスで、リングの外径がおよそ 48dp（セーフゾーンの 66dp に十分収まる）。
// 前景とモノクロ（テーマアイコン）のリングは同じ大きさ・同じ中心（#379）。
func TestAndroidAdaptiveIconRingIsAbout48dp(t *testing.T) {
	res := filepath.Join("..", "..", "build", "android", "app", "src", "main", "res")
	for density, scale := range map[string]float64{"mdpi": 1, "hdpi": 1.5, "xhdpi": 2, "xxhdpi": 3, "xxxhdpi": 4} {
		var bounds [2]image.Rectangle
		for i, layer := range []string{"foreground", "monochrome"} {
			b, err := fs.ReadFile(os.DirFS(res), "drawable-"+density+"/ic_launcher_"+layer+".png")
			require.NoError(t, err)
			img, err := png.Decode(bytes.NewReader(b))
			require.NoError(t, err)
			canvas := 108 * scale
			require.EqualValues(t, canvas, img.Bounds().Dx(), "%s %s: 108dp のキャンバス", density, layer)
			require.EqualValues(t, canvas, img.Bounds().Dy(), "%s %s", density, layer)
			// 縁のアンチエイリアスの薄い画素を除き、ほぼ不透明（≥ 0.78）の画素でリングを測る。
			bounds[i] = opaqueBounds(img, 200)
			dp := float64(bounds[i].Dx()) / scale
			assert.InDelta(t, 48, dp, 1.0, "%s %s: リングの外径（dp）", density, layer)
			assert.InDelta(t, 54, float64(bounds[i].Min.X+bounds[i].Max.X)/2/scale, 0.5, "%s %s: 横の中心", density, layer)
			assert.InDelta(t, 54, float64(bounds[i].Min.Y+bounds[i].Max.Y)/2/scale, 0.5, "%s %s: 縦の中心", density, layer)
		}
		assert.Equal(t, bounds[0], bounds[1], fmt.Sprintf("%s: 前景とモノクロのリングは同じ大きさ", density))
	}
}

// 前景はボーン（#f5f5f4）一色のリングとフラップだけで、枠（地）もロゴの「プリズムのかすみ」（紫・青の半透明の層）も含まない（#379・#542）。
// 地は ic_launcher_background（#1c1c1a）が担う。かすみは色味のある画素なので、不透明度が 0 でない画素がすべてボーン色であることで確かめる。
func TestAndroidAdaptiveIconForegroundHasNoPrismHaze(t *testing.T) {
	res := filepath.Join("..", "..", "build", "android", "app", "src", "main", "res")
	for _, density := range []string{"mdpi", "hdpi", "xhdpi", "xxhdpi", "xxxhdpi"} {
		b, err := fs.ReadFile(os.DirFS(res), "drawable-"+density+"/ic_launcher_foreground.png")
		require.NoError(t, err)
		img, err := png.Decode(bytes.NewReader(b))
		require.NoError(t, err)
		bounds := img.Bounds()
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
				if c.A == 0 {
					continue
				}
				if c.R < 0xf0 || c.G < 0xf0 || c.B < 0xf0 {
					t.Fatalf("%s: (%d,%d) に、ボーン（#f5f5f4）でない画素 %v（枠や、プリズムのかすみが残っている）", density, x, y, c)
				}
			}
		}
	}
}

// 古いランチャーアイコン（mipmap）は、共通の枠つきの 1024px マスター（build/appicon.png）を縮めたもの（#542）。
// マスターのリングの外径は 600/1024（≒ 0.586）なので、タイルでもその比率で、中心はタイルの中心。
// マスターの比率を見るので、アダプティブの前景（108dp のキャンバスで 48dp）とは比率が違う。
func TestAndroidLauncherMipmapRingMatchesMaster(t *testing.T) {
	res := filepath.Join("..", "..", "build", "android", "app", "src", "main", "res")
	for density, scale := range map[string]float64{"mdpi": 1, "hdpi": 1.5, "xhdpi": 2, "xxhdpi": 3, "xxxhdpi": 4} {
		for _, name := range []string{"ic_launcher", "ic_launcher_round"} {
			b, err := fs.ReadFile(os.DirFS(res), "mipmap-"+density+"/"+name+".png")
			require.NoError(t, err)
			img, err := png.Decode(bytes.NewReader(b))
			require.NoError(t, err)
			tile := 48 * scale
			require.EqualValues(t, tile, img.Bounds().Dx(), "%s %s: 48dp のタイル", density, name)
			require.EqualValues(t, tile, img.Bounds().Dy(), "%s %s", density, name)
			// リング（ボーン）は、地（#1c1c1a）よりずっと明るい画素。縁のアンチエイリアスの薄い画素・枠の内側のハイライト・光は除く。
			ring := image.Rectangle{Min: img.Bounds().Max, Max: img.Bounds().Min}
			for y := range img.Bounds().Dy() {
				for x := range img.Bounds().Dx() {
					if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); c.A == 255 && c.R > 0xc0 && c.G > 0xc0 && c.B > 0xc0 {
						ring.Min.X, ring.Min.Y = min(ring.Min.X, x), min(ring.Min.Y, y)
						ring.Max.X, ring.Max.Y = max(ring.Max.X, x+1), max(ring.Max.Y, y+1)
					}
				}
			}
			// 外径がタイルの 600/1024。縁の量子化（±1px）と薄い画素の除外を見て、±1.5px の幅で許す。
			assert.InDelta(t, tile*600/1024, float64(ring.Dx()), 1.5, "%s %s: リングの外径（px）", density, name)
			assert.InDelta(t, tile*600/1024, float64(ring.Dy()), 1.5, "%s %s", density, name)
			assert.InDelta(t, tile/2, float64(ring.Min.X+ring.Max.X)/2, 0.75, "%s %s: 横の中心", density, name)
			assert.InDelta(t, tile/2, float64(ring.Min.Y+ring.Max.Y)/2, 0.75, "%s %s: 縦の中心", density, name)
		}
	}
}

// 古いランチャーアイコン（mipmap）は共通の枠つきマスターの縮小なので、マスターの右側にあるプリズムのかすみ（紫・青の弧）が残る（#542。
// アダプティブの前景・monochrome には入れない。#379 の「アダプティブにはプリズムを載せない」は維持）。
// 色味の強い画素（不透明で RGB の差が 12 を超える。タイルの縁の半透明の画素は除く）は、枠・リング・フタ・光（無彩色）には無いので、このかすみだけ。
// かすみがマスターの右の限られた領域（リングの右縁のあたり）を出ず、面積も小さいことを確かめる。
func TestAndroidLauncherMipmapPrismHazeStaysInPlace(t *testing.T) {
	res := filepath.Join("..", "..", "build", "android", "app", "src", "main", "res")
	for _, density := range []string{"mdpi", "hdpi", "xhdpi", "xxhdpi", "xxxhdpi"} {
		for _, name := range []string{"ic_launcher", "ic_launcher_round"} {
			b, err := fs.ReadFile(os.DirFS(res), "mipmap-"+density+"/"+name+".png")
			require.NoError(t, err)
			img, err := png.Decode(bytes.NewReader(b))
			require.NoError(t, err)
			size := float64(img.Bounds().Dx())
			tinted := 0
			for y := range img.Bounds().Dy() {
				for x := range img.Bounds().Dx() {
					c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
					if c.A != 255 || max(c.R, c.G, c.B)-min(c.R, c.G, c.B) <= 12 {
						continue
					}
					tinted++
					fx, fy := (float64(x)+0.5)/size, (float64(y)+0.5)/size
					if fx < 0.70 || fx > 0.84 || fy < 0.44 || fy > 0.72 {
						t.Fatalf("%s %s: (%d,%d) に、かすみの領域（右縁）の外の色味のある画素 %v", density, name, x, y, c)
					}
				}
			}
			assert.LessOrEqual(t, float64(tinted)/(size*size), 0.006, "%s %s: 色味のある画素の面積", density, name)
		}
	}
}
