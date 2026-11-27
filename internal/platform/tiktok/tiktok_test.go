package tiktok

import (
	"testing"

	"postin.one/internal/platform"
)

func TestCheck(t *testing.T) {
	info := creatorInfo{PrivacyOptions: []string{"PUBLIC_TO_EVERYONE", "SELF_ONLY"}, DuetDisabled: true, MaxDuration: 60}
	valid := Settings{Mode: "direct", Privacy: "PUBLIC_TO_EVERYONE", Consent: true}
	post := platform.Post{Caption: "hi", Media: platform.Media{Duration: 30}}
	if err := check(valid, info, post); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*Settings, *platform.Post){
		"no consent":          func(s *Settings, _ *platform.Post) { s.Consent = false },
		"no mode":             func(s *Settings, _ *platform.Post) { s.Mode = "" },
		"no privacy":          func(s *Settings, _ *platform.Post) { s.Privacy = "" },
		"privacy not offered": func(s *Settings, _ *platform.Post) { s.Privacy = "FOLLOWER_OF_CREATOR" },
		"duet disabled":       func(s *Settings, _ *platform.Post) { s.Duet = true },
		"disclose, no choice": func(s *Settings, _ *platform.Post) { s.Disclose = true },
		"label, no disclose":  func(s *Settings, _ *platform.Post) { s.YourBrand = true },
		"private branded":     func(s *Settings, _ *platform.Post) { s.Disclose, s.BrandedContent, s.Privacy = true, true, "SELF_ONLY" },
		"too long":            func(_ *Settings, p *platform.Post) { p.Media.Duration = 61 },
		"too long, via inbox": func(s *Settings, p *platform.Post) { s.Mode, p.Media.Duration = "inbox", 61 },
	}
	for name, change := range cases {
		s, p := valid, post
		change(&s, &p)
		if check(s, info, p) == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestChunks(t *testing.T) {
	for _, size := range []int64{1, singleChunk, singleChunk + 1, 250 << 20} {
		each, total := chunks(size)
		last := size - each*(total-1)
		if total < 1 || last <= 0 || last > 2*each || each > singleChunk {
			t.Errorf("size %d: %d chunks of %d, last %d", size, total, each, last)
		}
	}
}
