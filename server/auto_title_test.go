package server

import "testing"

func TestAutoTitleMayReplace(t *testing.T) {
	for _, current := range []string{"", defaultConversationTitle, legacyDefaultConversationTitle, "first message preview"} {
		if !autoTitleMayReplace(current, "first message preview") {
			t.Fatalf("expected %q to be replaceable", current)
		}
	}
	if autoTitleMayReplace("title renamed by the user", "first message preview") {
		t.Fatal("manual title must not be overwritten")
	}
}

func TestAutoTitleIsUsable(t *testing.T) {
	for _, generated := range []string{"", defaultConversationTitle, legacyDefaultConversationTitle} {
		if autoTitleIsUsable(generated) {
			t.Fatalf("placeholder title %q must be rejected", generated)
		}
	}
	if !autoTitleIsUsable("Organize project settings") {
		t.Fatal("generated title should be accepted")
	}
}
