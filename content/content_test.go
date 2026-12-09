package content

import "testing"

// TestLoad ensures the embedded content.yaml parses and has the fields the
// page relies on. This runs in CI, so a malformed or incomplete edit to
// content.yaml fails the build before it can deploy a broken page.
func TestLoad(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatalf("content.yaml failed to parse: %v", err)
	}

	if c.Domain == "" {
		t.Error("domain is empty")
	}
	if c.Profile.Name == "" {
		t.Error("profile.name is empty")
	}
	if c.Profile.Handle == "" {
		t.Error("profile.handle is empty")
	}
	if c.Profile.Bio == "" {
		t.Error("profile.bio is empty")
	}

	if len(c.SocialLinks) == 0 {
		t.Error("no social_links defined")
	}
	for i, l := range c.SocialLinks {
		if l.Label == "" || l.URL == "" || l.Icon == "" {
			t.Errorf("social_links[%d] missing label, url, or icon: %+v", i, l)
		}
	}

	for i, l := range c.QuickLinks {
		if l.Label == "" || l.URL == "" {
			t.Errorf("quick_links[%d] missing label or url: %+v", i, l)
		}
	}

	if len(c.Identities) == 0 {
		t.Error("no identities defined")
	}
	for i, id := range c.Identities {
		if id == "" {
			t.Errorf("identities[%d] is empty", i)
		}
	}
}

func TestHelpers(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.instagram.com/imvinhnguyen/": "instagram.com/imvinhnguyen",
		"mailto:a@b.com":       "a@b.com",
		"https://sudovinh.com": "sudovinh.com",
	} {
		if got := (Link{URL: in}).Display(); got != want {
			t.Errorf("Display(%q) = %q, want %q", in, got, want)
		}
	}
	y := YouTube{EmbedURL: "https://www.youtube.com/embed/vZEKF-0tA74?autoplay=1&mute=1"}
	if got := y.VideoID(); got != "vZEKF-0tA74" {
		t.Errorf("VideoID = %q", got)
	}
}
