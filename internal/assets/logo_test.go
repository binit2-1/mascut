package assets

import "testing"

func TestOnlyTheSameBrand(t *testing.T) {
	for _, c := range []struct {
		title, name string
		want        bool
	}{
		{"IntelliJ IDEA", "intel", false}, {"Google Classroom", "go", false}, {"Hashnode", "node", false}, {"Amazon Q", "amazon", false},
		{"JavaScript", "java", false}, {"MetaMask", "meta", false}, {"JetBrains PyCharm", "arm", false}, {"Claude Code", "claude", false},
		{"Claude AI", "claude", true}, {"Next.js", "next", true}, {"Microsoft Excel", "Excel", true}, {"Google Chrome", "chrome", true},
		{"C++", "c++", true}, {"Docker", "Docker logo", true}, {"Vue", "", false},
	} {
		if got := sameBrand(c.title, c.name); got != c.want {
			t.Errorf("%q for %q: %v", c.title, c.name, got)
		}
	}
}
