package app

import "testing"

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
