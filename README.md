### tiny-skia

[![CI](https://github.com/zerocgo/tiny-skia/actions/workflows/ci.yml/badge.svg)](https://github.com/zerocgo/tiny-skia/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/zerocgo/tiny-skia.svg)](https://pkg.go.dev/github.com/zerocgo/tiny-skia)

Zero-`cgo` Go bindings for [`tiny-skia`](https://github.com/linebender/tiny-skia) powered by [`scarf`](https://github.com/ekesti/scarf).

Anti-aliased CPU 2D vector drawing (paths, rounded rectangles, ovals, solid/linear/radial gradient shaders, strokes, dashes, clip masks, layer compositing, blend modes, transforms) to premultiplied RGBA8 buffers, `*image.RGBA`, or PNG with `CGO_ENABLED=0` across 64-bit `linux`, `darwin`, and `windows` (`amd64` and `arm64`).

#### Usage

```sh
go get github.com/zerocgo/tiny-skia
```

```go
pm, err := tinyskia.NewPixmap(256, 256)
if err != nil {
	log.Fatal(err)
}
defer pm.Close()

pm.Fill(tinyskia.Color{R: 255, G: 255, B: 255, A: 255})

pb := tinyskia.NewPathBuilder()
defer pb.Close()
pb.PushRoundedRect(24, 24, 208, 208, 32, 32)
card, err := pb.Finish()
if err != nil {
	log.Fatal(err)
}
defer card.Close()

paint := tinyskia.LinearGradientPaint(
	tinyskia.Point{X: 24, Y: 24},
	tinyskia.Point{X: 232, Y: 232},
	[]tinyskia.GradientStop{
		{Position: 0, Color: tinyskia.Color{R: 230, G: 57, B: 70, A: 255}},
		{Position: 1, Color: tinyskia.Color{R: 69, G: 123, B: 157, A: 255}},
	},
	tinyskia.SpreadModePad,
)
pm.FillPath(card, paint, tinyskia.FillRuleWinding, tinyskia.Identity())

img, err := pm.ToImage()
```

Use `NewMask` + `FillPathMasked` / `StrokePathMasked` for clip masking, `DrawPixmap` for layer compositing with opacity and filter quality, and `RgbaBytes()`, `CopyRgbaInto(dst)`, `EncodePng()`, or `WritePNG(w)` for pixel/PNG export.

#### Benchmarks

Measured on Linux `amd64` (Ryzen 7 PRO 8840HS, Go 1.27.3 `CGO_ENABLED=0`, release `cdylib` with `lto = "fat"`, reproducible via `just bench`):

| Workload | Time/op | Go Heap Allocs |
| --- | ---: | ---: |
| `FillRect` 512x512 linear gradient | `1.06 ms` | `0 B` (`0 allocs`) |
| `FillPath` 16-point star on 512x512 | `399 µs` | `0 B` (`0 allocs`) |
| `StrokePath` 16-point star on 512x512 | `525 µs` | `0 B` (`0 allocs`) |
| `CopyRgbaInto` 512x512 (1 MB readout) | `19.7 µs` (`53.3 GB/s`) | `0 B` (`0 allocs`) |

### License

[MIT](LICENSE). Made by [Ray](https://github.com/so1ve) & [Ekesti Labs](https://github.com/ekesti) with ♥️
