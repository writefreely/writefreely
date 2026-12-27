//go:build sqlite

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
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/writeas/impart"
)

// newPostsErrorTestApp returns an App with a user and their public blog, "matt".
func newPostsErrorTestApp(t *testing.T) (*App, *User) {
	t.Helper()

	app := newSignupTestApp(t)
	u := &User{Username: "matt", HashedPass: []byte("x")}
	if err := app.db.CreateUser(app.cfg, u, "Matt", ""); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return app, u
}

// breakPosts makes every query for posts fail.
func breakPosts(t *testing.T, app *App) {
	t.Helper()

	if _, err := app.db.Exec("ALTER TABLE posts RENAME TO posts_gone"); err != nil {
		t.Fatalf("rename posts table: %v", err)
	}
}

func fetchOutbox(app *App, page string) (*httptest.ResponseRecorder, error) {
	r := httptest.NewRequest("GET", "/api/collections/matt/outbox?page="+page, nil)
	r = mux.SetURLVars(r, map[string]string{"alias": "matt"})
	w := httptest.NewRecorder()
	return w, handleFetchCollectionOutbox(app, w, r)
}

func assertStatus(t *testing.T, err error, status int) {
	t.Helper()

	httpErr, ok := err.(impart.HTTPError)
	if !ok || httpErr.Status != status {
		t.Errorf("got error %v, want HTTP status %d", err, status)
	}
}

func TestOutboxPage(t *testing.T) {
	app, _ := newPostsErrorTestApp(t)

	w, err := fetchOutbox(app, "1")
	if err != nil || w.Code != http.StatusOK {
		t.Errorf("page 1: got status %d, error %v", w.Code, err)
	}

	_, err = fetchOutbox(app, "9223372036854775807")
	assertStatus(t, err, http.StatusNotFound)

	breakPosts(t, app)
	_, err = fetchOutbox(app, "1")
	assertStatus(t, err, http.StatusInternalServerError)
}

func TestViewFeedPostsError(t *testing.T) {
	for _, tag := range []string{"", "news"} {
		app, _ := newPostsErrorTestApp(t)
		view := func() (*httptest.ResponseRecorder, error) {
			r := httptest.NewRequest("GET", "/matt/feed/", nil)
			r = mux.SetURLVars(r, map[string]string{"collection": "matt", "tag": tag})
			w := httptest.NewRecorder()
			return w, ViewFeed(app, w, r)
		}

		if w, err := view(); err != nil || w.Body.Len() == 0 {
			t.Errorf("tag %q: got %d bytes, error %v", tag, w.Body.Len(), err)
		}

		breakPosts(t, app)
		_, err := view()
		assertStatus(t, err, http.StatusInternalServerError)
	}
}

func TestCompileFullExportPostsError(t *testing.T) {
	app, u := newPostsErrorTestApp(t)

	export, err := compileFullExport(app, u)
	if err != nil {
		t.Fatalf("compile export: %v", err)
	}
	if len(*export.Collections) != 1 {
		t.Errorf("got %d collections, want 1", len(*export.Collections))
	}

	breakPosts(t, app)
	if _, err = compileFullExport(app, u); err == nil {
		t.Error("expected an error when posts can't be retrieved")
	}
}
