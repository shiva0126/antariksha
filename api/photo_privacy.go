package api

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"math/bits"
)

// Photo privacy and duplicate detection for matrimony photos.

// photoHash is a 64-bit difference hash: the image reduced to 9×8 greys,
// each bit saying whether a pixel is brighter than its right neighbour.
// Near-identical photos (re-saved, resized) differ in only a few bits.
func photoHash(img image.Image) int64 {
	g := grey(img, 9, 8)
	var h uint64
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			h <<= 1
			if g[y*9+x] > g[y*9+x+1] {
				h |= 1
			}
		}
	}
	return int64(h)
}

func hashDistance(a, b int64) int { return bits.OnesCount64(uint64(a ^ b)) }

// grey averages img into a w×h grid of luminance values.
func grey(img image.Image, w, h int) []float64 {
	b := img.Bounds()
	out := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/w, b.Min.X+(x+1)*b.Dx()/w
			y0, y1 := b.Min.Y+y*b.Dy()/h, b.Min.Y+(y+1)*b.Dy()/h
			var sum float64
			var n int
			for yy := y0; yy < max(y1, y0+1); yy += max(1, (y1-y0)/4) {
				for xx := x0; xx < max(x1, x0+1); xx += max(1, (x1-x0)/4) {
					r, g, bl, _ := img.At(xx, yy).RGBA()
					sum += 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bl)
					n++
				}
			}
			out[y*w+x] = sum / float64(max(n, 1))
		}
	}
	return out
}

// blurPhoto renders a heavily blurred copy: the photo reduced to a 12-pixel
// wide grid of averages, then smoothly enlarged. Faces are not recognisable.
func blurPhoto(img image.Image) []byte {
	b := img.Bounds()
	const gw = 12
	gh := max(1, gw*b.Dy()/max(1, b.Dx()))
	type rgb struct{ r, g, b float64 }
	grid := make([]rgb, gw*gh)
	for y := 0; y < gh; y++ {
		for x := 0; x < gw; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/gw, b.Min.X+(x+1)*b.Dx()/gw
			y0, y1 := b.Min.Y+y*b.Dy()/gh, b.Min.Y+(y+1)*b.Dy()/gh
			var c rgb
			n := 0
			for yy := y0; yy < max(y1, y0+1); yy += max(1, (y1-y0)/6) {
				for xx := x0; xx < max(x1, x0+1); xx += max(1, (x1-x0)/6) {
					r, g, bl, _ := img.At(xx, yy).RGBA()
					c.r, c.g, c.b = c.r+float64(r>>8), c.g+float64(g>>8), c.b+float64(bl>>8)
					n++
				}
			}
			n = max(n, 1)
			grid[y*gw+x] = rgb{c.r / float64(n), c.g / float64(n), c.b / float64(n)}
		}
	}
	const ow = 360
	oh := max(1, ow*b.Dy()/max(1, b.Dx()))
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))
	at := func(x, y int) rgb { return grid[min(max(y, 0), gh-1)*gw+min(max(x, 0), gw-1)] }
	for y := 0; y < oh; y++ {
		fy := (float64(y)+0.5)*float64(gh)/float64(oh) - 0.5
		y0 := int(fy)
		if fy < 0 {
			y0 = -1
		}
		ty := fy - float64(y0)
		for x := 0; x < ow; x++ {
			fx := (float64(x)+0.5)*float64(gw)/float64(ow) - 0.5
			x0 := int(fx)
			if fx < 0 {
				x0 = -1
			}
			tx := fx - float64(x0)
			a, bb, c, d := at(x0, y0), at(x0+1, y0), at(x0, y0+1), at(x0+1, y0+1)
			mix := func(p, q, r, s float64) uint8 {
				return uint8((p*(1-tx)+q*tx)*(1-ty) + (r*(1-tx)+s*tx)*ty)
			}
			out.Set(x, y, color.RGBA{mix(a.r, bb.r, c.r, d.r), mix(a.g, bb.g, c.g, d.g), mix(a.b, bb.b, c.b, d.b), 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, out, &jpeg.Options{Quality: 70})
	return buf.Bytes()
}

// derivePhoto computes the hash and blurred copy of stored JPEG data.
func derivePhoto(data []byte) (int64, []byte, error) {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return 0, nil, err
	}
	return photoHash(img), blurPhoto(img), nil
}

// flagDuplicatePhoto files a moderation report when a newly published-profile
// photo closely matches a photo on another account (stolen photos are the
// commonest fake-profile tactic). It never hides anything by itself.
func (s *Server) flagDuplicatePhoto(ctx context.Context, owner string, hash int64) {
	rows, err := s.membersDB().Query(ctx, `SELECT DISTINCT p.owner,p.phash,a.handle FROM matrimony_photos p JOIN member_accounts a ON a.id=p.owner WHERE p.phash IS NOT NULL AND p.owner<>$1 AND p.draft_id IS NULL`, owner)
	if err != nil {
		return
	}
	var other, handle string
	for rows.Next() {
		var o, h string
		var ph int64
		if rows.Scan(&o, &ph, &h) == nil && hashDistance(ph, hash) <= 6 {
			other, handle = o, h
			break
		}
	}
	rows.Close()
	if other == "" {
		return
	}
	_, _ = s.membersDB().Exec(ctx, `INSERT INTO matrimony_reports(reporter,subject,reason,category,due_at)
 SELECT NULL,$1,$2,'fake',now()+INTERVAL '7 days' WHERE NOT EXISTS(SELECT 1 FROM matrimony_reports WHERE reporter IS NULL AND subject=$1 AND status='open' AND category='fake')`,
		owner, "Automatic check: a profile photo closely matches a photo on @"+handle+"'s account.")
}
