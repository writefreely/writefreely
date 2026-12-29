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
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestUserPostsOfManyUsers(t *testing.T) {
	var wg sync.WaitGroup
	for id := int64(1); id <= 1000; id++ {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			want := &[]PublicPost{}
			got, err := getCachedUserPosts(id, func() (*[]PublicPost, error) { return want, nil })
			assert.NoError(t, err)
			assert.Same(t, want, got)
		}(id)
	}
	wg.Wait()
}

func TestUserPostsAfterError(t *testing.T) {
	const userID = -1
	errBusy := errors.New("database is busy")

	_, err := getCachedUserPosts(userID, func() (*[]PublicPost, error) { return nil, errBusy })
	assert.Equal(t, errBusy, err)

	done := make(chan struct{})
	go func() {
		defer close(done)
		want := &[]PublicPost{}
		got, err := getCachedUserPosts(userID, func() (*[]PublicPost, error) { return want, nil })
		assert.NoError(t, err)
		assert.Same(t, want, got)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the second request still waits for the first one")
	}
}
