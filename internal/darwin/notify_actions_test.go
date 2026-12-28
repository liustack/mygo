//go:build darwin && !ios

package darwin

import (
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/egoist/mygo/internal/platform"
)

// TestActionIdentifiers checks the response's identifiers of a click and a
// dismissal against UserNotifications' constants.
func TestActionIdentifiers(t *testing.T) {
	load()
	for name, want := range map[string]string{
		"UNNotificationDefaultActionIdentifier": unDefaultActionIdentifier,
		"UNNotificationDismissActionIdentifier": unDismissActionIdentifier,
	} {
		p, err := purego.Dlsym(purego.RTLD_DEFAULT, name)
		if err != nil {
			t.Fatal(err)
		}
		if got := goString(**(**id)(unsafe.Pointer(&p))); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

// TestCategory checks the category made of a set of actions: named for
// them, the same name for the same set, each action with its options.
func TestCategory(t *testing.T) {
	load()
	actions := []platform.NotificationAction{
		{ID: "read", Title: "Mark as read"},
		{ID: "open", Title: "Open", Foreground: true},
		{ID: "delete", Title: "Delete", Destructive: true},
	}
	ident := categoryIdentifier(actions)
	// Must match Host.categoryIdentifier in internal/mobile/ios/Sources/MyGoHost/Host.swift.
	if want := "mygo.actions.gvcjr9c5i3fy"; ident != want {
		t.Fatalf("categoryIdentifier = %q, want %q", ident, want)
	}
	if !strings.HasPrefix(ident, "mygo.actions.") || ident != categoryIdentifier(slices.Clone(actions)) {
		t.Fatalf("categoryIdentifier = %q, not stable", ident)
	}
	other := slices.Clone(actions)
	other[0].Foreground = true
	if categoryIdentifier(other) == ident || categoryIdentifier(actions[:2]) == ident {
		t.Error("different actions have the same category")
	}
	t.Cleanup(func() {
		release(categories[ident])
		delete(categories, ident)
		delete(pendingCategories, ident)
	})
	withPool(func() {
		content := autorelease(alloc("UNMutableNotificationContent"))
		setCategory(content, actions)
		if got := goString(send(content, "categoryIdentifier")); got != ident {
			t.Errorf("categoryIdentifier = %q, want %q", got, ident)
		}
		if !pendingCategories[ident] {
			t.Error("the category is not pending")
		}
		buttons := arrayItems(send(categories[ident], "actions"))
		if len(buttons) != len(actions) {
			t.Fatalf("%d actions, want %d", len(buttons), len(actions))
		}
		for i, want := range []struct {
			id, title string
			options   int
		}{{"read", "Mark as read", 0}, {"open", "Open", 1 << 2}, {"delete", "Delete", 1 << 1}} {
			b := buttons[i]
			if id, title, opts := goString(send(b, "identifier")), goString(send(b, "title")), sendInt(b, "options"); id != want.id || title != want.title || opts != want.options {
				t.Errorf("action %d = %q %q %d, want %q %q %d", i, id, title, opts, want.id, want.title, want.options)
			}
		}
	})
}

// TestInputCategory checks the action made of one with Input: a
// UNTextInputNotificationAction with its field's button and placeholder,
// beside a plain one, in a category of its own.
func TestInputCategory(t *testing.T) {
	load()
	actions := []platform.NotificationAction{
		{ID: "read", Title: "Mark as read"},
		{ID: "reply", Title: "Reply", Input: true, InputPlaceholder: "Message", InputButton: "Send"},
	}
	ident := categoryIdentifier(actions)
	for _, change := range []func(a *platform.NotificationAction){
		func(a *platform.NotificationAction) { a.Input = false },
		func(a *platform.NotificationAction) { a.InputPlaceholder = "Answer" },
		func(a *platform.NotificationAction) { a.InputButton = "Answer" },
	} {
		other := slices.Clone(actions)
		change(&other[1])
		if categoryIdentifier(other) == ident {
			t.Errorf("%+v has the category of %+v", other[1], actions[1])
		}
	}
	t.Cleanup(func() {
		release(categories[ident])
		delete(categories, ident)
		delete(pendingCategories, ident)
	})
	withPool(func() {
		setCategory(autorelease(alloc("UNMutableNotificationContent")), actions)
		made := arrayItems(send(categories[ident], "actions"))
		if len(made) != 2 {
			t.Fatalf("%d actions, want 2", len(made))
		}
		takesText := func(a id) bool {
			return sendBool(a, "isKindOfClass:", uintptr(class("UNTextInputNotificationAction")))
		}
		if takesText(made[0]) {
			t.Error("a button takes text")
		}
		a := made[1]
		if !takesText(a) {
			t.Fatal("the action takes no text")
		}
		got := []string{goString(send(a, "identifier")), goString(send(a, "title")), goString(send(a, "textInputButtonTitle")), goString(send(a, "textInputPlaceholder"))}
		if want := []string{"reply", "Reply", "Send", "Message"}; !slices.Equal(got, want) {
			t.Errorf("the action has %q, want %q", got, want)
		}
	})
}

// TestTypedText reads the text of a response to an action with Input, and
// tells it from a response to a button, which has none.
func TestTypedText(t *testing.T) {
	load()
	withPool(func() {
		for _, text := range []string{"周六，\n下午 👍", ""} {
			resp := autorelease(alloc("UNTextInputNotificationResponse"))
			send(resp, "setValue:forKey:", uintptr(nsString(text)), uintptr(nsString("userText")))
			if got, typed := typedText(resp); !typed || got != text {
				t.Errorf("typedText = %q, %v, want %q", got, typed, text)
			}
		}
		if text, typed := typedText(autorelease(alloc("UNNotificationResponse"))); typed {
			t.Errorf("a button's response has the text %q", text)
		}
	})
}

// inputTestApp notes the actions the backend reports.
type inputTestApp struct {
	platform.AppHandler
	got []string
}

func (a *inputTestApp) NotificationAction(id, action string) {
	a.got = append(a.got, "tap "+id+" "+action)
}
func (a *inputTestApp) NotificationInput(id, action, text string) {
	a.got = append(a.got, "text "+id+" "+action+" "+text)
}

// TestActionResponse: a response with text, also an empty one, is reported
// as text, and one without as a tap.
func TestActionResponse(t *testing.T) {
	load()
	old := theBackend
	t.Cleanup(func() { theBackend = old })
	app := &inputTestApp{}
	theBackend = &Backend{h: app}
	actionResponse("m1", "read", "", false)
	actionResponse("m1", "reply", "Yes", true)
	actionResponse("m1", "reply", "", true)
	if want := []string{"tap m1 read", "text m1 reply Yes", "text m1 reply "}; !slices.Equal(app.got, want) {
		t.Errorf("got %q, want %q", app.got, want)
	}
}
