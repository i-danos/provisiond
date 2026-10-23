// Copyright (c) 2026, AT&T Intellectual Property. All rights reserved.
//
// SPDX-License-Identifier: GPL-2.0-only

// A02 phase 3, stage 3-F (F6): after a restart the getter must return the
// configuration that was last set (it is saved in the instance's config file), not
// the empty string, otherwise configd's read-back never matches.

package provisiond

import (
	"os"
	"path/filepath"
	"testing"
)

func withConfigFile(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "provisiond.conf")
}

func TestNewConfigReloadsTheSavedConfiguration(t *testing.T) {
	path := withConfigFile(t)
	const saved = `{"vyatta-system-v1:system":{"host-name":"r1"}}`
	if err := os.WriteFile(path, []byte(saved), 0600); err != nil {
		t.Fatal(err)
	}
	if got := newConfigAt(NewState(), path).Get(); got != saved {
		t.Fatalf("Get after a restart = %q, want the saved %q", got, saved)
	}
}

func TestNewConfigWithoutASavedFileIsEmpty(t *testing.T) {
	path := withConfigFile(t)
	if got := newConfigAt(NewState(), path).Get(); got != "" {
		t.Fatalf("Get without a saved file = %q, want empty", got)
	}
}

func TestSetThenGetReturnsWhatWasSet(t *testing.T) {
	path := withConfigFile(t)
	c := newConfigAt(NewState(), path)
	const v = `{"a":"b"}`
	if err := c.Set(v); err != nil {
		t.Fatal(err)
	}
	if got := c.Get(); got != v {
		t.Fatalf("Get = %q, want %q", got, v)
	}
	if got := newConfigAt(NewState(), path).Get(); got != v {
		t.Fatalf("a restarted instance reads %q, want %q", got, v)
	}
}
