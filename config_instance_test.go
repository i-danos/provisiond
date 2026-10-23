// Copyright (c) 2026, AT&T Intellectual Property. All rights reserved.
//
// SPDX-License-Identifier: GPL-2.0-only

// A02 phase 3, R2 item 2: the saved-configuration path belongs to a Config
// instance, not to a mutable package variable, so two instances with different
// files cannot interfere.

package provisiond

import (
	"path/filepath"
	"testing"
)

func TestConfigInstancesKeepSeparateFiles(t *testing.T) {
	dir := t.TempDir()
	a := newConfigAt(NewState(), filepath.Join(dir, "a.conf"))
	b := newConfigAt(NewState(), filepath.Join(dir, "b.conf"))
	if err := a.Set(`{"x":"a"}`); err != nil {
		t.Fatal(err)
	}
	if err := b.Set(`{"x":"b"}`); err != nil {
		t.Fatal(err)
	}
	if got := newConfigAt(NewState(), filepath.Join(dir, "a.conf")).Get(); got != `{"x":"a"}` {
		t.Fatalf("instance a reloads %q", got)
	}
	if got := newConfigAt(NewState(), filepath.Join(dir, "b.conf")).Get(); got != `{"x":"b"}` {
		t.Fatalf("instance b reloads %q", got)
	}
}
