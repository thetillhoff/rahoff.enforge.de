package main

import "testing"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Äpfel & Öl":              "aepfel-oel",
		"???":                     "seite",
		"":                        "seite",
		"Straße":                  "strasse",
		"  Silberring   Trauer  ": "silberring-trauer",
		"Lichtreflexe_Classic":    "lichtreflexe-classic",
		"Überraschung":            "ueberraschung",
		"a/b\\c":                  "a-b-c",
		"Schwarz-Weiß":            "schwarz-weiss",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSlugifyLimitsLength(t *testing.T) {
	long := ""
	for i := 0; i < 100; i++ {
		long += "a"
	}
	if got := slugify(long); len(got) > 60 {
		t.Fatalf("slug length %d", len(got))
	}
}
