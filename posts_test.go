/*
 * Copyright © 2020-2021 Musing Studio LLC.
 *
 * This file is part of WriteFreely.
 *
 * WriteFreely is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License, included
 * in the LICENSE file in this source code package.
 */

package writefreely

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/guregu/null/zero"
	"github.com/stretchr/testify/assert"
	"github.com/writefreely/writefreely/config"
)

func TestPostSummary(t *testing.T) {
	testCases := map[string]struct {
		given    Post
		expected string
	}{
		"no special chars":          {givenPost("Content."), "Content."},
		"HTML content":              {givenPost("Content <p>with a</p> paragraph."), "Content with a paragraph."},
		"content with escaped char": {givenPost("Content&#39;s all OK."), "Content's all OK."},
		"multiline content": {givenPost(`Content
in
multiple
lines.`), "Content in multiple lines."},
	}

	for name, test := range testCases {
		t.Run(name, func(t *testing.T) {
			actual := test.given.Summary()
			assert.Equal(t, test.expected, actual)
		})
	}
}

func givenPost(content string) Post {
	return Post{Title: zero.StringFrom("Title"), Content: content}
}

func TestExtractImageAltText(t *testing.T) {
	testCases := map[string]struct {
		content  string
		expected map[string]string
	}{
		"basic image": {
			"![a cat](https://example.com/cat.png)",
			map[string]string{"https://example.com/cat.png": "a cat"},
		},
		"image with title": {
			`![a cat](https://example.com/cat.png "Kitty")`,
			map[string]string{"https://example.com/cat.png": "a cat"},
		},
		"empty alt text is omitted": {
			"![](https://example.com/cat.png)",
			map[string]string{},
		},
		"whitespace-only alt text is omitted": {
			"![   ](https://example.com/cat.png)",
			map[string]string{},
		},
		"alt text is trimmed": {
			"![  a cat  ](https://example.com/cat.png)",
			map[string]string{"https://example.com/cat.png": "a cat"},
		},
		"multiple images": {
			"![cat](https://example.com/cat.png) and ![dog](https://example.com/dog.jpg)",
			map[string]string{
				"https://example.com/cat.png": "cat",
				"https://example.com/dog.jpg": "dog",
			},
		},
		"bare url has no alt text": {
			"See https://example.com/cat.png",
			map[string]string{},
		},
		"non-image markdown link ignored": {
			"[a link](https://example.com/page)",
			map[string]string{},
		},
	}

	for name, test := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expected, extractImageAltText(test.content))
		})
	}
}

func TestNewDraftPostAPIReturnsServedURL(t *testing.T) {
	cases := []struct {
		name       string
		singleUser bool
	}{
		{"multi-user", false},
		{"single-user", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app, router := newTemplateTestApp(t, func(cfg *config.Config) {
				cfg.App.SingleUser = tc.singleUser
			})
			u, _, _ := createTemplateTestUser(t, app, "draftuser")
			token, err := app.db.GetAccessToken(u.ID)
			assert.NoError(t, err)

			req := httptest.NewRequest("POST", "/api/posts", strings.NewReader(`{"body":"hello","title":"Draft"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Token "+token)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusCreated, rec.Code)

			var resp struct {
				Data struct {
					ID  string `json:"id"`
					URL string `json:"url"`
				} `json:"data"`
			}
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			assert.NotEmpty(t, resp.Data.ID)

			u2, err := url.Parse(resp.Data.URL)
			assert.NoError(t, err)
			assert.Equal(t, app.cfg.App.Host, u2.Scheme+"://"+u2.Host)
			getReq := httptest.NewRequest("GET", u2.Path, nil)
			getRec := httptest.NewRecorder()
			router.ServeHTTP(getRec, getReq)
			assert.Equal(t, http.StatusOK, getRec.Code, "returned url %s should resolve", resp.Data.URL)
			assert.Contains(t, getRec.Body.String(), "hello")
		})
	}
}
