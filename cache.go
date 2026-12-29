/*
 * Copyright © 2018 Musing Studio LLC.
 *
 * This file is part of WriteFreely.
 *
 * WriteFreely is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License, included
 * in the LICENSE file in this source code package.
 */

package writefreely

import (
	"sync"
	"time"
)

const (
	postsCacheTime = 4 * time.Second
)

type (
	postsCacheItem struct {
		Expire time.Time
		Posts  *[]PublicPost
		ready  chan struct{}
	}

	AuthCache struct {
		Alias, Pass, Token string
		BadPasses          map[string]bool

		expire time.Time
	}
)

var (
	userPostsCache = struct {
		sync.RWMutex
		users map[int64]postsCacheItem
	}{
		users: map[int64]postsCacheItem{},
	}
)

func CachePosts(userID int64, p *[]PublicPost) {
	finishUserPosts(userID, postsCacheItem{
		Expire: time.Now().Add(postsCacheTime),
		Posts:  p,
	})
}

// finishUserPosts stores the given item for the user, and wakes the requests
// that wait for it.
func finishUserPosts(userID int64, item postsCacheItem) {
	userPostsCache.Lock()
	defer userPostsCache.Unlock()

	if ready := userPostsCache.users[userID].ready; ready != nil {
		close(ready)
	}
	userPostsCache.users[userID] = item
}

// getCachedUserPosts returns the user's posts from the cache, or loads them. Only
// one request at a time loads the posts of a user, while others wait for it. If
// that fails, one of those tries again.
func getCachedUserPosts(userID int64, load func() (*[]PublicPost, error)) (*[]PublicPost, error) {
	for {
		if p := GetPostsCache(userID); p != nil {
			return p, nil
		}

		userPostsCache.Lock()
		ready := userPostsCache.users[userID].ready
		if ready == nil {
			userPostsCache.users[userID] = postsCacheItem{ready: make(chan struct{})}
			userPostsCache.Unlock()
			break
		}
		userPostsCache.Unlock()

		<-ready
	}

	p, err := load()
	if err != nil {
		finishUserPosts(userID, postsCacheItem{})
		return nil, err
	}

	CachePosts(userID, p)
	return p, nil
}

func GetPostsCache(userID int64) *[]PublicPost {
	userPostsCache.RLock()
	pci, ok := userPostsCache.users[userID]
	userPostsCache.RUnlock()
	if !ok {
		return nil
	}

	if pci.Expire.Before(time.Now()) {
		// Cache is expired
		return nil
	}
	return pci.Posts
}
