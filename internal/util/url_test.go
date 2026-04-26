package util

import "testing"

func TestNormalizeURL(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "StripUTMParams",
			input: "https://www.abilnews.com/berita/1/judul?utm_source=twitter&utm_medium=social",
			want:  "https://www.abilnews.com/berita/1/judul",
		},
		{
			name:  "StripFragment",
			input: "https://www.abilnews.com/berita/1/judul#section",
			want:  "https://www.abilnews.com/berita/1/judul",
		},
		{
			name:  "StripTrailingSlash",
			input: "https://www.abilnews.com/berita/1/judul/",
			want:  "https://www.abilnews.com/berita/1/judul",
		},
		{
			name:  "Lowercase",
			input: "https://www.AbilNews.com/Berita/1/Judul",
			want:  "https://www.abilnews.com/berita/1/judul",
		},
		{
			name:  "PreservesNonTrackingParams",
			input: "https://www.abilnews.com/berita/1/judul?page=2",
			want:  "https://www.abilnews.com/berita/1/judul?page=2",
		},
		{
			name:  "StripFbclid",
			input: "https://www.abilnews.com/berita/1/judul?fbclid=abc123",
			want:  "https://www.abilnews.com/berita/1/judul",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeURL(tc.input)
			if got != tc.want {
				t.Errorf("NormalizeURL(%q)\n got  %q\n want %q", tc.input, got, tc.want)
			}
		})
	}
}
