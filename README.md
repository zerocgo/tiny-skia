### tiny-skia

[![CI](https://github.com/zerocgo/tiny-skia/actions/workflows/ci.yml/badge.svg)](https://github.com/zerocgo/tiny-skia/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/zerocgo/tiny-skia.svg)](https://pkg.go.dev/github.com/zerocgo/tiny-skia)

Zero-`cgo` Go bindings for [`tiny-skia`](https://github.com/linebender/tiny-skia) powered by [`scarf`](https://github.com/ekesti/scarf).

Anti-aliased CPU 2D vector drawing (paths, fills, strokes, dashes, blend modes, transforms) to premultiplied RGBA8 buffers, `*image.RGBA`, or PNG with `CGO_ENABLED=0` across 64-bit `linux`, `darwin`, and `windows` (`amd64` and `arm64`).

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
pb.PushCircle(128, 128, 80)
circle, err := pb.Finish()
if err != nil {
	log.Fatal(err)
}
defer circle.Close()

pm.FillPath(
	circle,
	tinyskia.SolidPaint(tinyskia.Color{R: 230, G: 57, B: 70, A: 255}),
	tinyskia.FillRuleWinding{},
	tinyskia.Identity(),
)

img, err := pm.ToImage()
```

For zero-copy pixel reads or PNG export, call `pm.RgbaBytes()`, `pm.CopyRgbaInto(dst)`, or `pm.EncodePng()`.

### License

[MIT](LICENSE). Made by [Ray](https://github.com/so1ve) & [Ekesti Labs](https://github.com/ekesti) with ♥️
