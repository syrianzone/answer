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

package controller

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/apache/answer/pkg/htmltext"
	"github.com/apache/answer/pkg/ogcard"
	"github.com/gin-gonic/gin"
	"github.com/segmentfault/pacman/log"
)

// SiteOgCard serves the site-wide link preview card
func (tc *TemplateController) SiteOgCard(ctx *gin.Context) {
	tc.serveOgCard(ctx, tc.siteOgCard(ctx), "public, max-age=86400")
}

// QuestionOgCard serves the per-question link preview card.
// Every failure falls back to the site card so crawlers always get a
// picture, but with no-store so the generic card is never cached onto
// a real question URL.
func (tc *TemplateController) QuestionOgCard(ctx *gin.Context) {
	card := tc.siteOgCard(ctx)
	if tc.checkPrivateMode(ctx) {
		tc.serveOgCard(ctx, card, "no-store")
		return
	}
	id := strings.TrimSuffix(ctx.Param("id"), ".png")
	detail, err := tc.templateRenderController.QuestionDetail(ctx, id)
	if err != nil {
		tc.serveOgCard(ctx, card, "no-store")
		return
	}
	card.Title = detail.Title
	card.Description = htmltext.FetchExcerpt(detail.HTML, "...", 160)
	tags := make([]string, 0, len(detail.Tags))
	for _, tag := range detail.Tags {
		tags = append(tags, tag.DisplayName)
	}
	card.Tags = tags
	// short lifetime because question titles are editable
	tc.serveOgCard(ctx, card, "public, max-age=3600")
}

func (tc *TemplateController) siteOgCard(ctx *gin.Context) ogcard.Card {
	general, err := tc.siteInfoService.GetSiteGeneral(ctx)
	if err != nil {
		log.Error(err)
		// ogcard renders its brand fallback for an empty card
		return ogcard.Card{}
	}
	description := general.ShortDescription
	if description == "" {
		description = general.Description
	}
	domain := ""
	if parsedUrl, err := url.Parse(general.SiteUrl); err == nil {
		domain = parsedUrl.Host
	}
	// the site name is already the card's kicker, so the big line is the
	// description; with no description ogcard falls back to the brand card
	return ogcard.Card{
		Title:      description,
		SiteName:   general.Name,
		SiteDomain: domain,
	}
}

func (tc *TemplateController) serveOgCard(ctx *gin.Context, card ogcard.Card, cacheControl string) {
	img, err := ogcard.Render(card)
	if err != nil {
		log.Error(err)
		ctx.Header("Cache-Control", "no-store")
		ctx.Status(http.StatusInternalServerError)
		return
	}
	ctx.Header("Cache-Control", cacheControl)
	ctx.Data(http.StatusOK, "image/png", img)
}
