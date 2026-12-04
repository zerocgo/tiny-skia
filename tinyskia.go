package tinyskia

import stdimage "image"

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
		Color:     c,
		AntiAlias: true,
		BlendMode: BlendModeSourceOver{},
	}
}

// DefaultStroke returns a stroke with the given width, miter limit 4, butt caps, and miter joins.
func DefaultStroke(width float32) Stroke {
	return Stroke{
		Width:      width,
		MiterLimit: 4,
		LineCap:    LineCapButt{},
		LineJoin:   LineJoinMiter{},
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
