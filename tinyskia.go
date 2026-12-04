package tinyskia

import (
	stdimage "image"
	"io"
)

// Identity returns the 2D identity affine transform.
func Identity() Transform {
	return Transform{
		Sx: 1,
		Sy: 1,
	}
}

// SolidPaint returns an anti-aliased SourceOver paint with the given RGBA color.
func SolidPaint(c Color) Paint {
	return Paint{
		Shader:    ShaderSolid{Value: c},
		AntiAlias: true,
		BlendMode: BlendModeSourceOver,
	}
}

// LinearGradientPaint returns an anti-aliased SourceOver linear gradient paint.
func LinearGradientPaint(start, end Point, stops []GradientStop, spread SpreadMode) Paint {
	return Paint{
		Shader: ShaderLinearGradient{
			Start:  start,
			End:    end,
			Stops:  stops,
			Spread: spread,
		},
		AntiAlias: true,
		BlendMode: BlendModeSourceOver,
	}
}

// RadialGradientPaint returns an anti-aliased SourceOver radial gradient paint.
func RadialGradientPaint(start, end Point, radius float32, stops []GradientStop, spread SpreadMode) Paint {
	return Paint{
		Shader: ShaderRadialGradient{
			Start:  start,
			End:    end,
			Radius: radius,
			Stops:  stops,
			Spread: spread,
		},
		AntiAlias: true,
		BlendMode: BlendModeSourceOver,
	}
}

// DefaultStroke returns a stroke with the given width, miter limit 4, butt caps, and miter joins.
func DefaultStroke(width float32) Stroke {
	return Stroke{
		Width:      width,
		MiterLimit: 4,
		LineCap:    LineCapButt,
		LineJoin:   LineJoinMiter,
	}
}

// ToImage copies the pixmap's premultiplied RGBA8 pixels into a standard *image.RGBA.
func (o *Pixmap) ToImage() (*stdimage.RGBA, error) {
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, int(o.Width()), int(o.Height())))
	if _, err := o.CopyRgbaInto(img.Pix); err != nil {
		return nil, err
	}
	return img, nil
}

// WritePNG encodes the pixmap as PNG and writes it to w.
func (o *Pixmap) WritePNG(w io.Writer) error {
	pngBytes, err := o.EncodePng()
	if err != nil {
		return err
	}
	defer pngBytes.Close()
	_, err = w.Write(pngBytes.Bytes())
	return err
}
