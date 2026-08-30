package direct

import "testing"

func TestQualityFromURL(t *testing.T) {
	tests := map[string]int{
		"https://cdn.example/videos/42/1/1080/hash.m3u8?token=1": 1080,
		"https://cdn.example/video_name-720p.m3u8":               720,
		"https://cdn.example/unknown.m3u8":                       720,
	}
	for input, want := range tests {
		if got := qualityFromURL(input); got != want {
			t.Errorf("qualityFromURL(%q) = %d, want %d", input, got, want)
		}
	}
}
