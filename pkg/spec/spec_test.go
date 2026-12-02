package spec_test

import (
	"slices"
	"testing"

	"github.com/tx0tx/slacker/pkg/spec"
)

func TestTablesAreSortedAndUnique(t *testing.T) {
	t.Parallel()
	for name, list := range map[string][]string{"methods": spec.Methods(), "events": spec.Events(), "scopes": spec.Scopes()} {
		if len(list) == 0 || !slices.IsSorted(list) || len(slices.Compact(slices.Clone(list))) != len(list) {
			t.Errorf("%s: not sorted and unique (%d entries)", name, len(list))
		}
	}
}

func TestLookups(t *testing.T) {
	t.Parallel()
	post, found := spec.LookupMethod("chat.postMessage")
	if !found || !slices.Equal(post.Scopes[spec.Bot], []string{"chat:write"}) || !post.AcceptsToken(spec.Bot) {
		t.Fatalf("chat.postMessage = %+v", post)
	}
	if got := post.RequiredArgs(); !slices.Equal(got, []string{"channel"}) {
		t.Fatalf("RequiredArgs() = %v", got)
	}
	if approve, _ := spec.LookupMethod("admin.apps.approve"); approve.AcceptsToken(spec.Bot) || !approve.AcceptsToken(spec.User) {
		t.Fatal("admin.apps.approve should take user tokens only")
	}
	if authTest, _ := spec.LookupMethod("auth.test"); !authTest.AcceptsToken(spec.Bot) {
		t.Fatal("a method with no scopes takes any token")
	}
	if e, ok := spec.LookupEvent("app_mention"); !ok || !e.EventsAPI || !slices.Equal(e.Scopes, []string{"app_mentions:read"}) {
		t.Fatalf("app_mention = %+v", e)
	}
	if s, ok := spec.LookupScope("commands"); !ok || !s.Allows(spec.Bot) {
		t.Fatalf("commands = %+v", s)
	}
	for _, missing := range []bool{
		func() bool { _, ok := spec.LookupMethod("nope"); return ok }(),
		func() bool { _, ok := spec.LookupEvent("nope"); return ok }(),
		func() bool { _, ok := spec.LookupScope("nope"); return ok }(),
	} {
		if missing {
			t.Fatal("lookup of an unknown name succeeded")
		}
	}
}
