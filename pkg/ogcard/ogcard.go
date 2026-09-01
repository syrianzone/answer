/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

// Package ogcard renders 1200x630 PNG link-preview cards. Link previews are
// plain pictures, so no browser applies bidi reordering, font fallback, or
// Arabic shaping for us. Text is kept in logical order and layout is delegated
// to tdewolff/canvas, which runs a real bidi and shaping pipeline, so mixed
// Arabic/Latin titles come out in correct visual order with joined letters.
package ogcard

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"sync"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/rasterizer"
)

const (
	Width  = 1200
	Height = 630
)

type Card struct {
	Title       string   // question title or site name, logical order, Arabic/Latin/mixed
	Description string   // plain-text excerpt, may be empty
	SiteName    string   // e.g. "إجابات سوريا"
	SiteDomain  string   // e.g. "answers.syrian.zone"
	Tags        []string // optional, may be empty
}

//go:embed fonts/IBMPlexSansArabic-Regular.ttf
var fontRegular []byte

//go:embed fonts/IBMPlexSansArabic-Bold.ttf
var fontBold []byte

var (
	colGreen = color.RGBA{R: 0x55, G: 0x6A, B: 0x4E, A: 0xff}
	colTitle = color.RGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}
	colDesc  = color.RGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xff}
)

// Canvas units are set up as 1 unit = 1 px (rasterized at 1 dot per unit).
// Face sizes are given in points internally, hence the conversion.
const ptPerPx = 72.0 / 25.4

const (
	marginX  = 96.0
	barWidth = 16.0
	contentW = Width - 2*marginX

	siteTop  = 96.0 // top edge of the site name box, from canvas top
	siteSize = 32.0
	bandTop  = 168.0 // title/description block band
	bandH    = 318.0
	descSize = 30.0
	domSize  = 24.0
	domTop   = 498.0
	tagSize  = 24.0

	// Arabic wants leading around 1.5. IBM Plex Sans Arabic's natural line
	// height is already about 1.55em, so no extra stretch is needed.
	lineStretch = 0.0

	maxTitleLines = 3
)

var titleSizes = []float64{58, 52, 46}

var fontOnce = struct {
	sync.Once
	family *canvas.FontFamily
	err    error
}{}

func family() (*canvas.FontFamily, error) {
	fontOnce.Do(func() {
		fam := canvas.NewFontFamily("plex-sans-arabic")
		if err := fam.LoadFont(fontRegular, 0, canvas.FontRegular); err != nil {
			fontOnce.err = fmt.Errorf("ogcard: load regular font: %w", err)
			return
		}
		if err := fam.LoadFont(fontBold, 0, canvas.FontBold); err != nil {
			fontOnce.err = fmt.Errorf("ogcard: load bold font: %w", err)
			return
		}
		fontOnce.family = fam
	})
	return fontOnce.family, fontOnce.err
}

// Render draws a 1200x630 PNG link-preview card. Every path ends in a picture:
// if the full card cannot be laid out, it falls back to a brand-only card.
func Render(c Card) ([]byte, error) {
	if b, err := renderSafe(fullCard, c); err == nil {
		return b, nil
	}
	if b, err := renderSafe(brandCard, c); err == nil {
		return b, nil
	}
	return plainCard()
}

// renderSafe runs one card layout and converts panics into errors, so a
// shaping or layout failure degrades to the next fallback instead of crashing.
func renderSafe(draw func(*canvas.Context, Card) error, c Card) (b []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("ogcard: render panic: %v", r)
		}
	}()
	cv := canvas.New(Width, Height)
	ctx := canvas.NewContext(cv)
	paintBase(ctx)
	if err := draw(ctx, c); err != nil {
		return nil, err
	}
	return encode(rasterizer.Draw(cv, canvas.DPMM(1.0), canvas.DefaultColorSpace))
}

// paintBase draws the parts shared by every card: white background and the
// brand bar on the right edge, the RTL start side.
func paintBase(ctx *canvas.Context) {
	ctx.SetFillColor(canvas.White)
	ctx.DrawPath(0, 0, canvas.Rectangle(Width, Height))
	ctx.SetFillColor(colGreen)
	ctx.DrawPath(Width-barWidth, 0, canvas.Rectangle(barWidth, Height))
}

func fullCard(ctx *canvas.Context, c Card) error {
	title := strings.TrimSpace(c.Title)
	if title == "" {
		return errors.New("ogcard: empty title")
	}
	fam, err := family()
	if err != nil {
		return err
	}

	if site := strings.TrimSpace(c.SiteName); site != "" {
		face := fam.Face(siteSize*ptPerPx, canvas.FontBold, colGreen)
		txt := textBox(face, site, contentW, siteSize*2, canvas.Right)
		ctx.DrawText(marginX, Height-siteTop, txt)
	}

	drawTitleBlock(ctx, fam, title, strings.TrimSpace(c.Description))

	if dom := strings.TrimSpace(c.SiteDomain); dom != "" {
		face := fam.Face(domSize*ptPerPx, canvas.FontRegular, colGreen)
		txt := textBox(face, dom, contentW, domSize*2, canvas.Right)
		ctx.DrawText(marginX, Height-domTop, txt)
	}

	drawTags(ctx, fam, c)
	return nil
}

// drawTitleBlock lays out title and description in the center band. The fit
// policy drops description lines before it shrinks the title, so a long title
// costs the excerpt first and only then loses size itself.
func drawTitleBlock(ctx *canvas.Context, fam *canvas.FontFamily, title, desc string) {
	descFace := fam.Face(descSize*ptPerPx, canvas.FontRegular, colDesc)
	for _, descLines := range []int{2, 1, 0} {
		clampedDesc := clampToLines(descFace, desc, descLines)
		for _, size := range titleSizes {
			titleFace := fam.Face(size*ptPerPx, canvas.FontBold, colTitle)
			if countLines(titleFace, title) > maxTitleLines {
				continue
			}
			// ToText drops lines that pass the box height without telling
			// us, so a fit means the banded layout kept every line the
			// unbounded layout produced, and none stuck out horizontally.
			full := blockText(titleFace, title, descFace, clampedDesc, 0)
			txt := blockText(titleFace, title, descFace, clampedDesc, bandH)
			if txt.Lines() == full.Lines() && !txt.Overflows {
				ctx.DrawText(marginX, Height-bandTop, txt)
				return
			}
		}
	}
	// Nothing fit as-is: smallest size, no description, hard clamp with an
	// ellipsis so the card never overflows its band.
	titleFace := fam.Face(titleSizes[len(titleSizes)-1]*ptPerPx, canvas.FontBold, colTitle)
	clamped := clampToLines(titleFace, title, maxTitleLines)
	txt := blockText(titleFace, clamped, nil, "", bandH)
	ctx.DrawText(marginX, Height-bandTop, txt)
}

// blockText builds the vertically centered title(+description) block.
// Both parts live in one rich text so the whole block centers as a unit.
func blockText(titleFace *canvas.FontFace, title string, descFace *canvas.FontFace, desc string, h float64) *canvas.Text {
	rt := canvas.NewRichText(titleFace)
	rt.WriteString(title)
	if desc != "" && descFace != nil {
		rt.WriteFace(descFace, "\n"+desc)
	}
	return rt.ToText(contentW, h, canvas.Right, canvas.Middle, 0.0, lineStretch)
}

func drawTags(ctx *canvas.Context, fam *canvas.FontFamily, c Card) {
	tags := make([]string, 0, len(c.Tags))
	for _, t := range c.Tags {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	if len(tags) > 3 {
		tags = tags[:3]
	}
	face := fam.Face(tagSize*ptPerPx, canvas.FontRegular, colGreen)
	// Tags sit bottom left, mirrored from the domain; drop tags until the
	// joined line fits in half the content width so the two never collide.
	for len(tags) > 0 {
		line := strings.Join(tags, "  ·  ")
		txt := textBox(face, line, contentW/2, tagSize*2, canvas.Left)
		if !txt.Overflows && txt.Lines() == 1 {
			ctx.DrawText(marginX, Height-domTop, txt)
			return
		}
		tags = tags[:len(tags)-1]
	}
}

func textBox(face *canvas.FontFace, s string, w, h float64, halign canvas.TextAlign) *canvas.Text {
	rt := canvas.NewRichText(face)
	rt.WriteString(s)
	return rt.ToText(w, h, halign, canvas.Top, 0.0, lineStretch)
}

func countLines(face *canvas.FontFace, s string) int {
	rt := canvas.NewRichText(face)
	rt.WriteString(s)
	return rt.ToText(contentW, 0, canvas.Right, canvas.Top, 0.0, lineStretch).Lines()
}

// clampToLines returns s if it lays out within n lines, otherwise the longest
// rune prefix plus an ellipsis that does. Truncation happens on the logical
// string before shaping, so the remaining text still shapes and orders right.
func clampToLines(face *canvas.FontFace, s string, n int) string {
	if n <= 0 || s == "" {
		return ""
	}
	if countLines(face, s) <= n {
		return s
	}
	runes := []rune(s)
	lo, hi := 1, len(runes) // lo is always a fitting length, hi is not
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if countLines(face, strings.TrimRight(string(runes[:mid]), " ")+"…") <= n {
			lo = mid
		} else {
			hi = mid
		}
	}
	return strings.TrimRight(string(runes[:lo]), " ") + "…"
}

// brandCard is the fallback: brand bar plus a large centered site name. It
// must never depend on Card.Title or Card.Description.
func brandCard(ctx *canvas.Context, c Card) error {
	fam, err := family()
	if err != nil {
		return err
	}
	if site := strings.TrimSpace(c.SiteName); site != "" {
		face := fam.Face(64*ptPerPx, canvas.FontBold, colGreen)
		rt := canvas.NewRichText(face)
		rt.WriteString(site)
		txt := rt.ToText(contentW, Height/2, canvas.Center, canvas.Middle, 0.0, lineStretch)
		ctx.DrawText(marginX, Height/2+Height/4, txt)
	}
	if dom := strings.TrimSpace(c.SiteDomain); dom != "" {
		face := fam.Face(domSize*ptPerPx, canvas.FontRegular, colGreen)
		txt := textBox(face, dom, contentW, domSize*2, canvas.Center)
		ctx.DrawText(marginX, Height-domTop, txt)
	}
	return nil
}

// plainCard is the last resort when even canvas layout fails: background and
// brand bar drawn with the standard library only.
func plainCard() ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(Width-barWidth, 0, Width, Height), image.NewUniform(colGreen), image.Point{}, draw.Src)
	return encode(img)
}

func encode(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("ogcard: encode png: %w", err)
	}
	return buf.Bytes(), nil
}
