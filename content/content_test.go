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
	for in, want := range map[string]string{
		"https://www.youtube.com/embed/vZEKF-0tA74?autoplay=1&mute=1": "vZEKF-0tA74",
		"":                               "",
		"https://www.youtube.com/embed/": "",
		"https://www.youtube.com/watch?v=vZEKF-0tA74": "",
	} {
		if got := (YouTube{EmbedURL: in}).VideoID(); got != want {
			t.Errorf("VideoID(%q) = %q, want %q", in, got, want)
		}
	}

	mail := Link{Label: "Email", URL: "mailto:a@b.com"}
	web := Link{Label: "Site", URL: "https://sudovinh.com"}
	if !mail.IsEmail() {
		t.Error("mailto link should be an email")
	}
	if web.IsEmail() {
		t.Error("https link should not be an email")
	}
	second := Link{Label: "Other", URL: "mailto:c@d.com"}
	if got := (&Content{SocialLinks: []Link{web, mail, second}}).Email(); got != mail {
		t.Errorf("Email() = %+v, want first mailto link %+v", got, mail)
	}
	if got := (&Content{SocialLinks: []Link{web}}).Email(); got != (Link{}) {
		t.Errorf("Email() = %+v, want zero Link", got)
	}
}
