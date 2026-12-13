package main

import "testing"

func TestKoreanInfoboxName(t *testing.T) {
	cases := []struct {
		text, country, want string
	}{
		{"{{Infobox player\n|id=Bisu\n|name=김택용(金澤容)\n|country=South Korea", "KR", "김택용"},
		{"|name=안준호 (formerly 안기효)\n", "KR", "안준호"},
		{"|name=이예훈 (이에훈)\n", "KR", "이예훈"},
		{"|name=Dan Stemkoski\n", "US", ""},
		{"|name=章春雷\n", "CN", ""},
		{"|name=\n|romanized_name=Kim\n", "KR", ""},
		{"|id=Nobody\n", "KR", ""},
	}
	for _, c := range cases {
		if got := koreanInfoboxName(c.text, c.country); got != c.want {
			t.Errorf("koreanInfoboxName(%q, %s) = %q, want %q", c.text, c.country, got, c.want)
		}
	}
}
