package tinyskia

import (
	"math"
	"testing"
)

func buildBenchStar(b *testing.B, cx, cy, outerR, innerR float32, points int) *Path {
	b.Helper()
	pb := NewPathBuilder()
	defer pb.Close()

	total := points * 2
	for i := range total {
		angle := float64(i) * math.Pi / float64(points)
		r := outerR
		if i%2 == 1 {
			r = innerR
		}
		x := cx + r*float32(math.Cos(angle))
		y := cy + r*float32(math.Sin(angle))
		if i == 0 {
			pb.MoveTo(x, y)
		} else {
			pb.LineTo(x, y)
		}
	}
	pb.ClosePath()
	path, err := pb.Finish()
	if err != nil {
		b.Fatalf("Finish: %v", err)
	}
	return path
}

func BenchmarkFillRectGradient512(b *testing.B) {
	initTestLib(b)
	pm, err := NewPixmap(512, 512)
	if err != nil {
		b.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	paint := LinearGradientPaint(
		Point{X: 0, Y: 0},
		Point{X: 512, Y: 512},
		[]GradientStop{
			{Position: 0, Color: Color{R: 59, G: 130, B: 246, A: 255}},
			{Position: 1, Color: Color{R: 139, G: 92, B: 246, A: 255}},
		},
		SpreadModePad,
	)
	id := Identity()
	b.ResetTimer()
	for b.Loop() {
		pm.FillRect(0, 0, 512, 512, paint, id)
	}
}

func BenchmarkFillStarPath512(b *testing.B) {
	initTestLib(b)
	pm, err := NewPixmap(512, 512)
	if err != nil {
		b.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	star := buildBenchStar(b, 256, 256, 220, 95, 16)
	defer star.Close()

	paint := SolidPaint(Color{R: 16, G: 185, B: 129, A: 220})
	id := Identity()
	b.ResetTimer()
	for b.Loop() {
		pm.FillPath(star, paint, FillRuleWinding, id)
	}
}

func BenchmarkStrokeStarPath512(b *testing.B) {
	initTestLib(b)
	pm, err := NewPixmap(512, 512)
	if err != nil {
		b.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()

	star := buildBenchStar(b, 256, 256, 220, 95, 16)
	defer star.Close()

	paint := SolidPaint(Color{R: 239, G: 68, B: 68, A: 255})
	stroke := DefaultStroke(4.0)
	id := Identity()
	b.ResetTimer()
	for b.Loop() {
		pm.StrokePath(star, paint, stroke, id)
	}
}

func BenchmarkCopyRgbaInto512(b *testing.B) {
	initTestLib(b)
	pm, err := NewPixmap(512, 512)
	if err != nil {
		b.Fatalf("NewPixmap: %v", err)
	}
	defer pm.Close()
	pm.Fill(Color{R: 30, G: 41, B: 59, A: 255})

	dst := make([]byte, 512*512*4)
	b.SetBytes(int64(len(dst)))
	b.ResetTimer()
	for b.Loop() {
		if _, err := pm.CopyRgbaInto(dst); err != nil {
			b.Fatalf("CopyRgbaInto: %v", err)
		}
	}
}
