package util

import (
	"fmt"
	"testing"
)

func TestHash(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{
			input: "https://www.abilnews.com/berita/1/judul",
			want:  "3475d5b13b94a714329f4099fc2f707298a71324a6fd38ca767318dcf35c9caf",
		},
		{
			input: "abil keren banget ges",
			want:  "10ddf21cff70b21e679141f98fd619baccf28c3115f09071b14b274cd2598739",
		},
	}

	for n, tc := range cases {
		t.Run(fmt.Sprintf("Test_%d", n), func(t *testing.T) {
			got := Hash(tc.input)
			if got != tc.want {
				t.Errorf("Hash(%q)\n got  %q\n want %q", tc.input, got, tc.want)
			}
		})
	}
}
