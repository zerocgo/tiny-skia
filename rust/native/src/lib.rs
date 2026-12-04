#[allow(clippy::needless_pass_by_value)]
#[scarf::bridge]
pub mod tinyskia {
    use std::mem;
    use std::sync::{Mutex, PoisonError};

    use scarf::OwnedBytes;

    #[scarf(pod)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub struct Color {
        pub r: u8,
        pub g: u8,
        pub b: u8,
        pub a: u8,
    }

    #[scarf(pod)]
    #[derive(Clone, Copy, Debug, PartialEq)]
    pub struct Point {
        pub x: f32,
        pub y: f32,
    }

    #[scarf(pod)]
    #[derive(Clone, Copy, Debug, PartialEq)]
    pub struct Transform {
        pub sx: f32,
        pub kx: f32,
        pub ky: f32,
        pub sy: f32,
        pub tx: f32,
        pub ty: f32,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub enum FillRule {
        Winding,
        EvenOdd,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub enum LineCap {
        Butt,
        Round,
        Square,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub enum LineJoin {
        Miter,
        Round,
        Bevel,
    }

    #[scarf(export)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub enum BlendMode {
        SourceOver,
        Source,
        Multiply,
        Screen,
        Overlay,
        Darken,
        Lighten,
        Plus,
        Clear,
    }

    #[scarf(export)]
    #[derive(Clone, Debug, PartialEq, Eq)]
    pub enum SkiaError {
        InvalidDimensions { width: u32, height: u32 },
        InvalidPath(String),
        Encode(String),
        BufferTooSmall { need: usize, got: usize },
    }

    #[scarf(record)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub struct Paint {
        pub color: Color,
        pub anti_alias: bool,
        pub blend_mode: BlendMode,
    }

    #[scarf(record)]
    #[derive(Clone, Debug, PartialEq)]
    pub struct Stroke {
        pub width: f32,
        pub miter_limit: f32,
        pub line_cap: LineCap,
        pub line_join: LineJoin,
        pub dash: Vec<f32>,
        pub dash_offset: f32,
    }

    #[scarf(object)]
    pub struct PathBuilder {
        inner: Mutex<::tiny_skia::PathBuilder>,
    }

    #[scarf(object)]
    pub struct Path {
        inner: ::tiny_skia::Path,
    }

    #[scarf(object)]
    pub struct Pixmap {
        inner: Mutex<::tiny_skia::Pixmap>,
    }

    fn to_ts_color(color: Color) -> ::tiny_skia::Color {
        ::tiny_skia::Color::from_rgba8(color.r, color.g, color.b, color.a)
    }

    fn to_ts_transform(t: Transform) -> ::tiny_skia::Transform {
        ::tiny_skia::Transform {
            sx: t.sx,
            kx: t.kx,
            ky: t.ky,
            sy: t.sy,
            tx: t.tx,
            ty: t.ty,
        }
    }

    fn to_ts_fill_rule(rule: FillRule) -> ::tiny_skia::FillRule {
        match rule {
            FillRule::Winding => ::tiny_skia::FillRule::Winding,
            FillRule::EvenOdd => ::tiny_skia::FillRule::EvenOdd,
        }
    }

    fn to_ts_line_cap(cap: LineCap) -> ::tiny_skia::LineCap {
        match cap {
            LineCap::Butt => ::tiny_skia::LineCap::Butt,
            LineCap::Round => ::tiny_skia::LineCap::Round,
            LineCap::Square => ::tiny_skia::LineCap::Square,
        }
    }

    fn to_ts_line_join(join: LineJoin) -> ::tiny_skia::LineJoin {
        match join {
            LineJoin::Miter => ::tiny_skia::LineJoin::Miter,
            LineJoin::Round => ::tiny_skia::LineJoin::Round,
            LineJoin::Bevel => ::tiny_skia::LineJoin::Bevel,
        }
    }

    fn to_ts_blend_mode(mode: BlendMode) -> ::tiny_skia::BlendMode {
        match mode {
            BlendMode::SourceOver => ::tiny_skia::BlendMode::SourceOver,
            BlendMode::Source => ::tiny_skia::BlendMode::Source,
            BlendMode::Multiply => ::tiny_skia::BlendMode::Multiply,
            BlendMode::Screen => ::tiny_skia::BlendMode::Screen,
            BlendMode::Overlay => ::tiny_skia::BlendMode::Overlay,
            BlendMode::Darken => ::tiny_skia::BlendMode::Darken,
            BlendMode::Lighten => ::tiny_skia::BlendMode::Lighten,
            BlendMode::Plus => ::tiny_skia::BlendMode::Plus,
            BlendMode::Clear => ::tiny_skia::BlendMode::Clear,
        }
    }

    fn to_ts_paint(paint: Paint) -> ::tiny_skia::Paint<'static> {
        let mut out = ::tiny_skia::Paint::default();
        out.set_color(to_ts_color(paint.color));
        out.anti_alias = paint.anti_alias;
        out.blend_mode = to_ts_blend_mode(paint.blend_mode);
        out
    }

    fn to_ts_stroke(stroke: Stroke) -> ::tiny_skia::Stroke {
        let dash = if stroke.dash.is_empty() {
            None
        } else {
            ::tiny_skia::StrokeDash::new(stroke.dash, stroke.dash_offset)
        };
        ::tiny_skia::Stroke {
            width: stroke.width,
            miter_limit: stroke.miter_limit,
            line_cap: to_ts_line_cap(stroke.line_cap),
            line_join: to_ts_line_join(stroke.line_join),
            dash,
        }
    }

    impl PathBuilder {
        #[scarf(export)]
        pub fn new() -> Self {
            Self {
                inner: Mutex::new(::tiny_skia::PathBuilder::new()),
            }
        }

        #[scarf(export)]
        pub fn move_to(&self, x: f32, y: f32) {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .move_to(x, y);
        }

        #[scarf(export)]
        pub fn line_to(&self, x: f32, y: f32) {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .line_to(x, y);
        }

        #[scarf(export)]
        pub fn quad_to(&self, x1: f32, y1: f32, x: f32, y: f32) {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .quad_to(x1, y1, x, y);
        }

        #[scarf(export)]
        pub fn cubic_to(&self, x1: f32, y1: f32, x2: f32, y2: f32, x: f32, y: f32) {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .cubic_to(x1, y1, x2, y2, x, y);
        }

        #[scarf(export)]
        pub fn close_path(&self) {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .close();
        }

        #[scarf(export)]
        pub fn push_rect(&self, x: f32, y: f32, w: f32, h: f32) {
            if let Some(rect) = ::tiny_skia::Rect::from_xywh(x, y, w, h) {
                self.inner
                    .lock()
                    .unwrap_or_else(PoisonError::into_inner)
                    .push_rect(rect);
            }
        }

        #[scarf(export)]
        pub fn push_circle(&self, x: f32, y: f32, r: f32) {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .push_circle(x, y, r);
        }

        #[scarf(export)]
        pub fn finish(&self) -> Result<Path, SkiaError> {
            let mut guard = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let builder = mem::replace(&mut *guard, ::tiny_skia::PathBuilder::new());
            let path = builder
                .finish()
                .ok_or_else(|| SkiaError::InvalidPath("empty or invalid path".to_string()))?;
            Ok(Path { inner: path })
        }
    }

    impl Pixmap {
        #[scarf(export)]
        pub fn new(width: u32, height: u32) -> Result<Self, SkiaError> {
            let pixmap = ::tiny_skia::Pixmap::new(width, height)
                .ok_or(SkiaError::InvalidDimensions { width, height })?;
            Ok(Self {
                inner: Mutex::new(pixmap),
            })
        }

        #[scarf(export)]
        pub fn width(&self) -> u32 {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .width()
        }

        #[scarf(export)]
        pub fn height(&self) -> u32 {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .height()
        }

        #[scarf(export)]
        pub fn byte_len(&self) -> usize {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .data()
                .len()
        }

        #[scarf(export)]
        pub fn fill(&self, color: Color) {
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .fill(to_ts_color(color));
        }

        #[scarf(export)]
        pub fn fill_rect(
            &self,
            x: f32,
            y: f32,
            w: f32,
            h: f32,
            paint: Paint,
            transform: Transform,
        ) {
            let Some(rect) = ::tiny_skia::Rect::from_xywh(x, y, w, h) else {
                return;
            };
            let ts_paint = to_ts_paint(paint);
            let ts_transform = to_ts_transform(transform);
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .fill_rect(rect, &ts_paint, ts_transform, None);
        }

        #[scarf(export)]
        pub fn fill_path(&self, path: &Path, paint: Paint, rule: FillRule, transform: Transform) {
            let ts_paint = to_ts_paint(paint);
            let ts_rule = to_ts_fill_rule(rule);
            let ts_transform = to_ts_transform(transform);
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .fill_path(&path.inner, &ts_paint, ts_rule, ts_transform, None);
        }

        #[scarf(export)]
        pub fn stroke_path(&self, path: &Path, paint: Paint, stroke: Stroke, transform: Transform) {
            let ts_paint = to_ts_paint(paint);
            let ts_stroke = to_ts_stroke(stroke);
            let ts_transform = to_ts_transform(transform);
            self.inner
                .lock()
                .unwrap_or_else(PoisonError::into_inner)
                .stroke_path(&path.inner, &ts_paint, &ts_stroke, ts_transform, None);
        }

        #[scarf(export)]
        pub fn copy_rgba_into(&self, dst: &mut [u8]) -> Result<usize, SkiaError> {
            let pixmap = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let data = pixmap.data();
            if dst.len() < data.len() {
                return Err(SkiaError::BufferTooSmall {
                    need: data.len(),
                    got: dst.len(),
                });
            }
            dst[..data.len()].copy_from_slice(data);
            Ok(data.len())
        }

        #[scarf(export)]
        pub fn rgba_bytes(&self) -> OwnedBytes {
            let pixmap = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            OwnedBytes::new(pixmap.data().to_vec())
        }

        #[scarf(export)]
        pub fn encode_png(&self) -> Result<OwnedBytes, SkiaError> {
            let pixmap = self.inner.lock().unwrap_or_else(PoisonError::into_inner);
            let png = pixmap
                .encode_png()
                .map_err(|e| SkiaError::Encode(e.to_string()))?;
            Ok(OwnedBytes::new(png))
        }
    }
}

#[cfg(test)]
mod tests {
    use super::tinyskia::{
        BlendMode, Color, FillRule, LineCap, LineJoin, Paint, PathBuilder, Pixmap, SkiaError,
        Stroke, Transform,
    };

    const IDENTITY: Transform = Transform {
        sx: 1.0,
        kx: 0.0,
        ky: 0.0,
        sy: 1.0,
        tx: 0.0,
        ty: 0.0,
    };

    fn solid(r: u8, g: u8, b: u8, a: u8) -> Paint {
        Paint {
            color: Color { r, g, b, a },
            anti_alias: true,
            blend_mode: BlendMode::SourceOver,
        }
    }

    #[test]
    fn fills_rect_and_circle_path() {
        let pm = Pixmap::new(32, 32).unwrap();
        assert_eq!(
            (pm.width(), pm.height(), pm.byte_len()),
            (32, 32, 32 * 32 * 4)
        );

        pm.fill_rect(0.0, 0.0, 16.0, 32.0, solid(255, 0, 0, 255), IDENTITY);

        let pb = PathBuilder::new();
        pb.push_circle(24.0, 16.0, 6.0);
        let circle = pb.finish().unwrap();
        pm.fill_path(&circle, solid(0, 255, 0, 255), FillRule::Winding, IDENTITY);

        let bytes = pm.rgba_bytes();
        let left_idx = (16 * 32 + 4) * 4;
        assert_eq!(&bytes[left_idx..left_idx + 4], &[255, 0, 0, 255]);
        let right_idx = (16 * 32 + 24) * 4;
        assert_eq!(&bytes[right_idx..right_idx + 4], &[0, 255, 0, 255]);
    }

    #[test]
    fn strokes_cubic_bezier_and_encodes_png() {
        let pm = Pixmap::new(64, 64).unwrap();
        pm.fill(Color {
            r: 255,
            g: 255,
            b: 255,
            a: 255,
        });

        let pb = PathBuilder::new();
        pb.move_to(4.0, 32.0);
        pb.cubic_to(20.0, 8.0, 44.0, 56.0, 60.0, 32.0);
        let curve = pb.finish().unwrap();

        let stroke = Stroke {
            width: 4.0,
            miter_limit: 4.0,
            line_cap: LineCap::Round,
            line_join: LineJoin::Round,
            dash: vec![],
            dash_offset: 0.0,
        };
        pm.stroke_path(&curve, solid(0, 0, 255, 255), stroke, IDENTITY);

        let mut buf = vec![0u8; pm.byte_len()];
        let n = pm.copy_rgba_into(&mut buf).unwrap();
        assert_eq!(n, 64 * 64 * 4);
        // Curve passes through (32, 32) due to symmetry around the midpoint.
        let mid_idx = (32 * 64 + 32) * 4;
        assert_eq!(buf[mid_idx + 2], 255);
        assert!(buf[mid_idx] < 64);

        let png = pm.encode_png().unwrap();
        assert_eq!(
            &png[0..8],
            &[0x89, b'P', b'N', b'G', 0x0d, 0x0a, 0x1a, 0x0a]
        );
    }

    #[test]
    fn returns_typed_errors() {
        assert_eq!(
            Pixmap::new(0, 16).err(),
            Some(SkiaError::InvalidDimensions {
                width: 0,
                height: 16,
            })
        );

        let pb = PathBuilder::new();
        assert!(matches!(pb.finish(), Err(SkiaError::InvalidPath(_))));

        let pm = Pixmap::new(8, 8).unwrap();
        let mut small = [0u8; 4];
        assert_eq!(
            pm.copy_rgba_into(&mut small),
            Err(SkiaError::BufferTooSmall {
                need: 8 * 8 * 4,
                got: 4,
            })
        );
    }
}
