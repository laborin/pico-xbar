package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/laborin/pico-xbar/pkg/plugins"
)

func TestDefaultMenuClickRouting(t *testing.T) {
	a := &App{defaultMenuId: 7}
	calls := 0
	a.defaultMenuHandler = func(itemId, menuIndex int) {
		a.pluginsLock.Lock()
		defer a.pluginsLock.Unlock()
		calls++
		if itemId != 7 || menuIndex != 1 {
			t.Errorf("unexpected click: %d, %d", itemId, menuIndex)
		}
	}

	a.handleClick(8, 1)
	a.handleClick(7, 1)
	if calls != 1 {
		t.Fatalf("default menu received %d clicks, want 1", calls)
	}

	a.defaultMenuId = -1
	a.defaultMenuHandler = nil
	a.handleClick(7, 1)
	if calls != 1 {
		t.Fatal("removed default menu received a click")
	}
}

func TestRefreshAllReloadsExistingPlugin(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.defaultMenuId = -1
	pluginPath := filepath.Join(a.pluginDir, "tools.1d.sh")
	writePlugin := func(title string) {
		t.Helper()
		if err := os.WriteFile(pluginPath, []byte("#!/bin/sh\nprintf '%s\\n' '"+title+"'\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	writePlugin("Before")
	p := plugins.NewPlugin(pluginPath)
	a.plugins = map[string]*pluginEntry{pluginPath: {plugin: p}}

	updates := make(chan string, 4)
	p.OnRefresh = func(ctx context.Context, plugin *plugins.Plugin, err error) {
		if err != nil {
			updates <- err.Error()
			return
		}
		updates <- plugin.CurrentCycleItem().Text
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.Run(ctx)
	}()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("plugin did not stop")
		}
	}()

	awaitTitle := func(want string) {
		t.Helper()
		select {
		case got := <-updates:
			if got != want {
				t.Fatalf("plugin title = %q, want %q", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("plugin did not refresh to %q", want)
		}
	}
	awaitTitle("Before")
	writePlugin("After")
	a.RefreshAll()
	awaitTitle("After")
}
