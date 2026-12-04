package tinyskia

import (
	"bytes"
	"errors"
	"image/png"
	"os"
	"testing"

	scarf "github.com/ekesti/scarf/runtime"
)

func initTestLib(t testing.TB) {
	t.Helper()
	if p := os.Getenv("SCARF_TEST_LIB"); p != "" {
		SetDefaultOptions(scarf.WithPath(p))
		if err := Init(); err != nil {
			t.Fatalf("Init(%q): %v", p, err)
		}
		return
	}
	if err := Init(); err != nil {
		if os.Getenv("SCARF_REQUIRE_EMBEDDED") != "" {
			t.Fatalf("Init embedded library: %v", err)
		}
		t.Skipf("native library unavailable (set SCARF_TEST_LIB): %v", err)
	}
}

func TestFillRectAndCirclePath(t *testing.T) {
	initTestLib(t)

	pm, err := NewPixmap(64, 32)
	if err != nil {
		t.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	if pm.Width() != 64 || pm.Height() != 32 || pm.ByteLen() != 64*32*4 {
		t.Fatalf("dims = %dx%d (%d bytes)", pm.Width(), pm.Height(), pm.ByteLen())
	}

	pm.Fill(Color{R: 0, G: 0, B: 0, A: 255})
	pm.FillRect(0, 0, 32, 32, SolidPaint(Color{R: 255, G: 0, B: 0, A: 255}), Identity())

	pb := NewPathBuilder()
	defer pb.Close()
	pb.MoveTo(0, 0)
	pb.LineTo(32, 0)
	pb.LineTo(0, 32)
	pb.ClosePath()
	tri, err := pb.Finish()
	if err != nil {
		t.Fatalf("triangle Finish: %v", err)
	}
	defer tri.Close()
	pm.FillPath(tri, SolidPaint(Color{R: 0, G: 0, B: 255, A: 255}), FillRuleWinding, Identity())

	pb.PushCircle(48, 16, 10)
	circle, err := pb.Finish()
	if err != nil {
		t.Fatalf("PathBuilder.Finish: %v", err)
	}
	defer circle.Close()

	pm.FillPath(circle, SolidPaint(Color{R: 0, G: 255, B: 0, A: 255}), FillRuleWinding, Identity())

	img, err := pm.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 32 {
		t.Fatalf("bounds = %v, want 64x32", img.Bounds())
	}

	triPx := img.RGBAAt(4, 4)
	if triPx.R != 0 || triPx.G != 0 || triPx.B != 255 || triPx.A != 255 {
		t.Fatalf("triangle pixel = %+v, want blue", triPx)
	}
	left := img.RGBAAt(24, 24)
	if left.R != 255 || left.G != 0 || left.B != 0 || left.A != 255 {
		t.Fatalf("left pixel = %+v, want red", left)
	}
	center := img.RGBAAt(48, 16)
	if center.R != 0 || center.G != 255 || center.B != 0 || center.A != 255 {
		t.Fatalf("circle center pixel = %+v, want green", center)
	}
	corner := img.RGBAAt(63, 0)
	if corner.R != 0 || corner.G != 0 || corner.B != 0 || corner.A != 255 {
		t.Fatalf("corner pixel = %+v, want black", corner)
	}
}

func TestLinearAndRadialGradients(t *testing.T) {
	initTestLib(t)

	pm, err := NewPixmap(64, 32)
	if err != nil {
		t.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	linPaint := LinearGradientPaint(
		Point{X: 0, Y: 0},
		Point{X: 64, Y: 0},
		[]GradientStop{
			{Position: 0, Color: Color{R: 255, G: 0, B: 0, A: 255}},
			{Position: 1, Color: Color{R: 0, G: 0, B: 255, A: 255}},
		},
		SpreadModePad,
	)
	pm.FillRect(0, 0, 64, 32, linPaint, Identity())

	linImg, err := pm.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	left := linImg.RGBAAt(1, 16)
	mid := linImg.RGBAAt(32, 16)
	right := linImg.RGBAAt(62, 16)
	if left.R < 230 || left.B > 25 || left.A != 255 {
		t.Fatalf("linear gradient left = %+v, want near red", left)
	}
	if mid.R < 100 || mid.R > 155 || mid.B < 100 || mid.B > 155 || mid.G > 10 {
		t.Fatalf("linear gradient mid = %+v, want interpolated purple", mid)
	}
	if right.R > 25 || right.B < 230 || right.A != 255 {
		t.Fatalf("linear gradient right = %+v, want near blue", right)
	}

	radPM, err := NewPixmap(64, 64)
	if err != nil {
		t.Fatalf("NewPixmap: %v", err)
	}
	defer radPM.Close()

	radPaint := RadialGradientPaint(
		Point{X: 32, Y: 32},
		Point{X: 32, Y: 32},
		32,
		[]GradientStop{
			{Position: 0, Color: Color{R: 0, G: 255, B: 0, A: 255}},
			{Position: 1, Color: Color{R: 255, G: 0, B: 0, A: 255}},
		},
		SpreadModePad,
	)
	radPM.FillRect(0, 0, 64, 64, radPaint, Identity())

	radImg, err := radPM.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	center := radImg.RGBAAt(32, 32)
	half := radImg.RGBAAt(48, 32)
	edge := radImg.RGBAAt(63, 32)
	if center.G < 230 || center.R > 25 {
		t.Fatalf("radial gradient center = %+v, want near green", center)
	}
	if half.R < 100 || half.R > 155 || half.G < 100 || half.G > 155 {
		t.Fatalf("radial gradient half-radius = %+v, want interpolated yellow", half)
	}
	if edge.R < 230 || edge.G > 25 {
		t.Fatalf("radial gradient edge = %+v, want near red", edge)
	}
}

func TestClipMask(t *testing.T) {
	initTestLib(t)

	pm, err := NewPixmap(64, 64)
	if err != nil {
		t.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	mask, err := NewMask(64, 64)
	if err != nil {
		t.Fatalf("NewMask: %v", err)
	}
	defer mask.Close()
	if mask.Width() != 64 || mask.Height() != 64 {
		t.Fatalf("mask dims = %dx%d, want 64x64", mask.Width(), mask.Height())
	}

	pb := NewPathBuilder()
	defer pb.Close()

	pb.PushRect(16, 16, 32, 32)
	outerClip, err := pb.Finish()
	if err != nil {
		t.Fatalf("outerClip Finish: %v", err)
	}
	defer outerClip.Close()
	mask.FillPath(outerClip, FillRuleWinding, false, Identity())

	pb.PushRect(0, 0, 64, 64)
	fullRect, err := pb.Finish()
	if err != nil {
		t.Fatalf("fullRect Finish: %v", err)
	}
	defer fullRect.Close()

	pm.FillPathMasked(fullRect, SolidPaint(Color{R: 255, G: 0, B: 0, A: 255}), FillRuleWinding, Identity(), mask)
	img, err := pm.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	if px := img.RGBAAt(32, 32); px.R != 255 || px.A != 255 {
		t.Fatalf("inside mask pixel = %+v, want red", px)
	}
	if px := img.RGBAAt(4, 4); px.A != 0 {
		t.Fatalf("outside mask pixel = %+v, want transparent", px)
	}

	// Intersect mask to (24, 24, 16, 16) and stroke a diagonal across the whole canvas.
	pb.PushRect(24, 24, 16, 16)
	innerClip, err := pb.Finish()
	if err != nil {
		t.Fatalf("innerClip Finish: %v", err)
	}
	defer innerClip.Close()
	mask.IntersectPath(innerClip, FillRuleWinding, false, Identity())

	pb.MoveTo(0, 0)
	pb.LineTo(64, 64)
	diag, err := pb.Finish()
	if err != nil {
		t.Fatalf("diag Finish: %v", err)
	}
	defer diag.Close()

	pm.Fill(Color{R: 0, G: 0, B: 0, A: 0})
	pm.StrokePathMasked(diag, SolidPaint(Color{R: 0, G: 255, B: 0, A: 255}), DefaultStroke(6), Identity(), mask)
	img, err = pm.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	if px := img.RGBAAt(32, 32); px.G != 255 || px.A != 255 {
		t.Fatalf("inside intersected mask stroke = %+v, want green", px)
	}
	if px := img.RGBAAt(18, 18); px.A != 0 {
		t.Fatalf("outside intersected mask stroke = %+v, want transparent", px)
	}

	// Invert mask: previously outside pixels are now drawn, inside pixels clipped.
	mask.Invert()
	pm.Fill(Color{R: 0, G: 0, B: 0, A: 0})
	pm.FillPathMasked(fullRect, SolidPaint(Color{R: 0, G: 0, B: 255, A: 255}), FillRuleWinding, Identity(), mask)
	img, err = pm.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	if px := img.RGBAAt(4, 4); px.B != 255 || px.A != 255 {
		t.Fatalf("inverted mask outside pixel = %+v, want blue", px)
	}
	if px := img.RGBAAt(32, 32); px.A != 0 {
		t.Fatalf("inverted mask inside pixel = %+v, want transparent", px)
	}

	// Clear mask blocks all subsequent masked draws.
	mask.Clear()
	pm.Fill(Color{R: 0, G: 0, B: 0, A: 0})
	pm.FillPathMasked(fullRect, SolidPaint(Color{R: 255, G: 255, B: 255, A: 255}), FillRuleWinding, Identity(), mask)
	img, err = pm.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	if px := img.RGBAAt(4, 4); px.A != 0 {
		t.Fatalf("cleared mask pixel = %+v, want transparent", px)
	}
}

func TestDrawPixmapCompositing(t *testing.T) {
	initTestLib(t)

	base, err := NewPixmap(32, 32)
	if err != nil {
		t.Fatalf("NewPixmap(base): %v", err)
	}
	defer base.Close()
	base.Fill(Color{R: 255, G: 0, B: 0, A: 255})

	overlay, err := NewPixmap(16, 16)
	if err != nil {
		t.Fatalf("NewPixmap(overlay): %v", err)
	}
	defer overlay.Close()
	overlay.Fill(Color{R: 0, G: 0, B: 255, A: 255})

	base.DrawPixmap(8, 8, overlay, 0.5, BlendModeSourceOver, FilterQualityBilinear, Identity())

	img, err := base.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	outside := img.RGBAAt(2, 2)
	if outside.R != 255 || outside.G != 0 || outside.B != 0 || outside.A != 255 {
		t.Fatalf("outside overlay = %+v, want red", outside)
	}
	blended := img.RGBAAt(16, 16)
	if blended.R < 115 || blended.R > 140 || blended.B < 115 || blended.B > 140 || blended.G != 0 || blended.A != 255 {
		t.Fatalf("blended overlay = %+v, want ~50/50 red+blue", blended)
	}

	// Self-compositing must not deadlock.
	base.DrawPixmap(0, 0, base, 1.0, BlendModeSourceOver, FilterQualityNearest, Identity())
}

func TestRoundedRectAndOval(t *testing.T) {
	initTestLib(t)

	pm, err := NewPixmap(64, 32)
	if err != nil {
		t.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	pb := NewPathBuilder()
	defer pb.Close()

	pb.PushRoundedRect(0, 0, 32, 32, 10, 10)
	rrect, err := pb.Finish()
	if err != nil {
		t.Fatalf("rounded rect Finish: %v", err)
	}
	defer rrect.Close()
	pm.FillPath(rrect, SolidPaint(Color{R: 255, G: 0, B: 0, A: 255}), FillRuleWinding, Identity())

	pb.PushOval(32, 4, 32, 24)
	oval, err := pb.Finish()
	if err != nil {
		t.Fatalf("oval Finish: %v", err)
	}
	defer oval.Close()
	pm.FillPath(oval, SolidPaint(Color{R: 0, G: 255, B: 0, A: 255}), FillRuleWinding, Identity())

	img, err := pm.ToImage()
	if err != nil {
		t.Fatalf("ToImage: %v", err)
	}
	if px := img.RGBAAt(16, 16); px.R != 255 || px.A != 255 {
		t.Fatalf("rounded rect center = %+v, want red", px)
	}
	if px := img.RGBAAt(0, 0); px.A != 0 {
		t.Fatalf("rounded rect corner = %+v, want transparent", px)
	}
	if px := img.RGBAAt(48, 16); px.G != 255 || px.A != 255 {
		t.Fatalf("oval center = %+v, want green", px)
	}
	if px := img.RGBAAt(32, 4); px.A != 0 {
		t.Fatalf("oval bounding corner = %+v, want transparent", px)
	}
}

func TestStrokeCubicBezierAndCopyAndPNG(t *testing.T) {
	initTestLib(t)

	pm, err := NewPixmap(64, 64)
	if err != nil {
		t.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	pm.Fill(Color{R: 255, G: 255, B: 255, A: 255})

	pb := NewPathBuilder()
	defer pb.Close()
	pb.MoveTo(4, 32)
	pb.CubicTo(20, 8, 44, 56, 60, 32)
	curve, err := pb.Finish()
	if err != nil {
		t.Fatalf("PathBuilder.Finish: %v", err)
	}
	defer curve.Close()

	stroke := DefaultStroke(4)
	stroke.LineCap = LineCapRound
	stroke.LineJoin = LineJoinRound
	pm.StrokePath(curve, SolidPaint(Color{R: 0, G: 0, B: 255, A: 255}), stroke, Identity())

	buf := make([]byte, pm.ByteLen())
	n, err := pm.CopyRgbaInto(buf)
	if err != nil {
		t.Fatalf("CopyRgbaInto: %v", err)
	}
	if n != 64*64*4 {
		t.Fatalf("CopyRgbaInto wrote %d bytes, want %d", n, 64*64*4)
	}

	ob := pm.RgbaBytes()
	defer ob.Close()
	if !bytes.Equal(buf, ob.Bytes()) {
		t.Fatalf("CopyRgbaInto and RgbaBytes differ")
	}

	// Symmetric S-curve passes directly through (32, 32).
	mid := (32*64 + 32) * 4
	if buf[mid+2] != 255 || buf[mid] >= 64 || buf[mid+3] != 255 {
		t.Fatalf("midpoint pixel = %v, want blue", buf[mid:mid+4])
	}

	var pngBuf bytes.Buffer
	if err := pm.WritePNG(&pngBuf); err != nil {
		t.Fatalf("WritePNG: %v", err)
	}

	decoded, err := png.Decode(&pngBuf)
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	if decoded.Bounds().Dx() != 64 || decoded.Bounds().Dy() != 64 {
		t.Fatalf("decoded png bounds = %v, want 64x64", decoded.Bounds())
	}
}

func TestTypedErrors(t *testing.T) {
	initTestLib(t)

	_, err := NewPixmap(0, 32)
	var dimErr SkiaErrorInvalidDimensions
	if !errors.As(err, &dimErr) || dimErr.Width != 0 || dimErr.Height != 32 {
		t.Fatalf("expected SkiaErrorInvalidDimensions{0, 32}, got %T (%v)", err, err)
	}

	_, err = NewMask(32, 0)
	var maskDimErr SkiaErrorInvalidDimensions
	if !errors.As(err, &maskDimErr) || maskDimErr.Width != 32 || maskDimErr.Height != 0 {
		t.Fatalf("expected SkiaErrorInvalidDimensions{32, 0}, got %T (%v)", err, err)
	}

	pb := NewPathBuilder()
	defer pb.Close()
	_, err = pb.Finish()
	var pathErr SkiaErrorInvalidPath
	if !errors.As(err, &pathErr) {
		t.Fatalf("expected SkiaErrorInvalidPath, got %T (%v)", err, err)
	}

	pm, err := NewPixmap(16, 16)
	if err != nil {
		t.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	_, err = pm.CopyRgbaInto(make([]byte, 8))
	var smallErr SkiaErrorBufferTooSmall
	if !errors.As(err, &smallErr) || smallErr.Need != 16*16*4 || smallErr.Got != 8 {
		t.Fatalf("expected SkiaErrorBufferTooSmall, got %T (%v)", err, err)
	}
}
