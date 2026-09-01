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

package ogcard

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"testing"
)

const (
	siteNameFixture = "إجابات سوريا"
	domainFixture   = "answers.syrian.zone"
)

var titleFixtures = map[string]string{
	"mixed":      "ربط libVLC مباشرةً من Swift 6 - إصدار 3.0.21",
	"arabic":     "كيف نقدر نشحن رصيد لتطبيق شام كاش؟",
	"latin":      "How to top up Paymera from Sham Cash?",
	"longarabic": "في ظل الانقطاع المتكرر للتيار الكهربائي والإنترنت في مختلف المحافظات السورية، ما هي أفضل الطرق العملية والمجربة للحفاظ على اتصال مستقر بالشبكة؟",
}

func renderFixture(t *testing.T, name, title string) []byte {
	t.Helper()
	b, err := Render(Card{
		Title:       title,
		Description: "شرح عملي خطوة بخطوة مع الأدوات المطلوبة والبدائل المتاحة حالياً.",
		SiteName:    siteNameFixture,
		SiteDomain:  domainFixture,
		Tags:        []string{"شبكات", "إنترنت"},
	})
	if err != nil {
		t.Fatalf("Render(%s): %v", name, err)
	}
	// Optional visual inspection aid, not part of the assertions.
	if os.Getenv("OGCARD_DUMP") != "" {
		_ = os.WriteFile("/tmp/ogcard-"+name+".png", b, 0o644)
	}
	return b
}

func decode(t *testing.T, b []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	return img
}

func TestRenderFixtures(t *testing.T) {
	for name, title := range titleFixtures {
		t.Run(name, func(t *testing.T) {
			b := renderFixture(t, name, title)
			if len(b) == 0 {
				t.Fatal("empty PNG")
			}
			img := decode(t, b)
			if w, h := img.Bounds().Dx(), img.Bounds().Dy(); w != Width || h != Height {
				t.Fatalf("got %dx%d, want %dx%d", w, h, Width, Height)
			}
		})
	}
}

func TestDifferentTitlesDifferentBytes(t *testing.T) {
	a := renderFixture(t, "arabic", titleFixtures["arabic"])
	b := renderFixture(t, "latin", titleFixtures["latin"])
	if bytes.Equal(a, b) {
		t.Fatal("different titles produced identical PNGs")
	}
}

func TestArabicTitleInkPlacement(t *testing.T) {
	img := decode(t, renderFixture(t, "arabic", titleFixtures["arabic"]))
	// Scan the title band only, and stop short of the brand bar on the right.
	minX, maxX := Width, -1
	for y := int(bandTop); y < int(bandTop+bandH); y++ {
		for x := 0; x < Width-int(barWidth)-4; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r < 0xf000 || g < 0xf000 || b < 0xf000 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if maxX < 0 {
		t.Fatal("no ink in the title band")
	}
	rightEdge := Width - int(marginX)
	if maxX < rightEdge-40 {
		t.Fatalf("rightmost ink at x=%d, want near right margin x=%d", maxX, rightEdge)
	}
	if minX < int(marginX) {
		t.Fatalf("ink at x=%d, left of the left margin x=%d", minX, int(marginX))
	}
}

func TestEmptyTitleFallsBackToBrandCard(t *testing.T) {
	b, err := Render(Card{SiteName: siteNameFixture, SiteDomain: domainFixture})
	if err != nil {
		t.Fatalf("Render with empty title: %v", err)
	}
	if os.Getenv("OGCARD_DUMP") != "" {
		_ = os.WriteFile("/tmp/ogcard-brand.png", b, 0o644)
	}
	img := decode(t, b)
	if w, h := img.Bounds().Dx(), img.Bounds().Dy(); w != Width || h != Height {
		t.Fatalf("got %dx%d, want %dx%d", w, h, Width, Height)
	}
}
