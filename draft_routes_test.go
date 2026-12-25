/*
 * Copyright © 2026 Musing Studio LLC.
 *
 * This file is part of WriteFreely.
 *
 * WriteFreely is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License, included
 * in the LICENSE file in this source code package.
 */

package writefreely

import (
	"net/http"
	"strings"
	"testing"

	"github.com/writefreely/writefreely/config"
)

func TestDraftEditRoutes(t *testing.T) {
	for _, single := range []bool{false, true} {
		name, blog, view := "MultiUser", "/tester", "/"
		if single {
			name, blog, view = "SingleUser", "", "/d/"
		}
		t.Run(name, func(t *testing.T) {
			app, router := newTemplateTestApp(t, func(cfg *config.Config) { cfg.App.SingleUser = single })
			u, coll, _ := createTemplateTestUser(t, app, "tester")
			owner := []*http.Cookie{loginCookie(t, app, u)}
			for _, s := range []string{"edit", "meta"} {
				title, content := s, "body of "+s
				if _, err := app.db.CreatePost(u.ID, coll.ID, &SubmittedPost{Title: &title, Content: &content}); err != nil {
					t.Fatal(err)
				}
				rec := assertRendersCleanly(t, router, "GET", blog+"/"+s, nil, http.StatusOK)
				if !strings.Contains(rec.Body.String(), content) {
					t.Errorf("%s/%s didn't show the post", blog, s)
				}
			}
			title, content := "Draft", "draft body"
			d, err := app.db.CreatePost(u.ID, 0, &SubmittedPost{Title: &title, Content: &content})
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range []string{"/edit", "/edit/meta"} {
				assertRendersCleanly(t, router, "GET", "/d/"+d.ID+p, owner, http.StatusOK)
			}
			if single {
				return
			}
			other, _, _ := createTemplateTestUser(t, app, "other")
			for _, p := range []string{"/edit", "/edit/meta"} {
				rec, _ := renderedRequest(t, router, "GET", "/d/"+d.ID+p, []*http.Cookie{loginCookie(t, app, other)})
				if loc := rec.Header().Get("Location"); rec.Code != http.StatusFound || loc != view+d.ID {
					t.Errorf("non-owner %s: got %d %q, want 302 to %q", p, rec.Code, loc, view+d.ID)
				}
			}
		})
	}
}
