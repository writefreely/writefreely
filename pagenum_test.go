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

import "testing"

func TestParsePageNum(t *testing.T) {
	tests := []struct {
		in   string
		want int
		err  error
	}{
		{"", 1, nil},
		{"abc", 1, nil},
		{"-5", 1, nil},
		{"0", 1, nil},
		{"1", 1, nil},
		{"42", 42, nil},
		{"1000000", 1000000, nil},
		{"1000001", 0, ErrCollectionPageNotFound},
		// Largest 64-bit integer
		{"9223372036854775807", 0, ErrCollectionPageNotFound},
		// Too large for any integer type
		{"99999999999999999999999", 0, ErrCollectionPageNotFound},
	}
	for _, tc := range tests {
		got, err := parsePageNum(tc.in)
		if got != tc.want || err != tc.err {
			t.Errorf("parsePageNum(%q) = %d, %v; want %d, %v", tc.in, got, err, tc.want, tc.err)
		}
	}
}
