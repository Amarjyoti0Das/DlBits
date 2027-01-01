package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckSkillFile(t *testing.T) {
	root := t.TempDir()
	agentsDir := filepath.Join(root, ".agents")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentsDir, "GUIDE.md"), []byte("skills/demo/SKILL.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	valid := "---\nname: demo\ndescription: Use when testing demo skills\n---\n\n# Demo\n"
	if got := checkSkillFile(root, ".agents/skills/demo/SKILL.md", []byte(valid)); len(got) != 0 {
		t.Fatalf("expected valid skill to pass, got %v", got)
	}

	cases := []struct {
		name    string
		rel     string
		content string
		want    string
	}{
		{
			name:    "missing frontmatter",
			rel:     ".agents/skills/demo/SKILL.md",
			content: "# No frontmatter\n",
			want:    "missing valid YAML frontmatter",
		},
		{
			name:    "mismatched name",
			rel:     ".agents/skills/demo/SKILL.md",
			content: "---\nname: other\ndescription: Use when testing\n---\n",
			want:    "must match directory",
		},
		{
			name:    "bad description prefix",
			rel:     ".agents/skills/demo/SKILL.md",
			content: "---\nname: demo\ndescription: Helper for demo\n---\n",
			want:    "must start with \"Use when \"",
		},
		{
			name:    "unlinked skill",
			rel:     ".agents/skills/orphan/SKILL.md",
			content: "---\nname: orphan\ndescription: Use when testing orphan\n---\n",
			want:    "not routed in .agents/GUIDE.md",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := checkSkillFile(root, tc.rel, []byte(tc.content))
			joined := strings.Join(got, "\n")
			if !strings.Contains(joined, tc.want) {
				t.Fatalf("got %q, want substring %q", joined, tc.want)
			}
		})
	}
}
