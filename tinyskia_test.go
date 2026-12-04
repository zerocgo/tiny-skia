package tinyskia

import (
	"bytes"
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	scarf "github.com/ekesti/scarf/runtime"
)

func testLibPath(t testing.TB) string {
	t.Helper()
	if p := os.Getenv("SCARF_TEST_LIB"); p != "" {
		return p
	}
	return filepath.Join("target", "release", scarf.PlatformLibFilename(DefaultLibName))
}

func initDefaultForTest(t testing.TB) {
	t.Helper()
	SetDefaultOptions(scarf.WithPath(testLibPath(t)))
	if err := Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
}

func TestFillRectAndCirclePath(t *testing.T) {
	initDefaultForTest(t)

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
	pm.FillPath(tri, SolidPaint(Color{R: 0, G: 0, B: 255, A: 255}), FillRuleWinding{}, Identity())

	pb.PushCircle(48, 16, 10)
	circle, err := pb.Finish()
	if err != nil {
		t.Fatalf("PathBuilder.Finish: %v", err)
	}
	defer circle.Close()

	pm.FillPath(circle, SolidPaint(Color{R: 0, G: 255, B: 0, A: 255}), FillRuleWinding{}, Identity())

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

func TestStrokeCubicBezierAndCopyAndPNG(t *testing.T) {
	initDefaultForTest(t)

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
	stroke.LineCap = LineCapRound{}
	stroke.LineJoin = LineJoinRound{}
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

	pngBytes, err := pm.EncodePng()
	if err != nil {
		t.Fatalf("EncodePng: %v", err)
	}
	defer pngBytes.Close()

	decoded, err := png.Decode(bytes.NewReader(pngBytes.Bytes()))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	if decoded.Bounds().Dx() != 64 || decoded.Bounds().Dy() != 64 {
		t.Fatalf("decoded png bounds = %v, want 64x64", decoded.Bounds())
	}
}

func TestTypedErrors(t *testing.T) {
	initDefaultForTest(t)

	_, err := NewPixmap(0, 32)
	var dimErr SkiaErrorInvalidDimensions
	if !errors.As(err, &dimErr) || dimErr.Width != 0 || dimErr.Height != 32 {
		t.Fatalf("expected SkiaErrorInvalidDimensions{0, 32}, got %T (%v)", err, err)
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
