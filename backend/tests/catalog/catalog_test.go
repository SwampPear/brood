package catalog_test

import (
	. "github.com/SwampPear/brood/backend/internal/catalog"

	"os"
	"path/filepath"
	"slices"
	"testing"
)

func file(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSkillsAreNamedByFolderAndDescribedByFrontmatter(t *testing.T) {
	project := t.TempDir()
	skills := filepath.Join(project, ".tools", ".skills")
	file(t, filepath.Join(skills, "hello", "SKILL.md"), "---\nname: other\ndescription: prove it works\n---\n\n# hello\n")
	file(t, filepath.Join(skills, "hello", "refs", "SKILL.md"), "---\ndescription: inside a skill, so not one\n---\n")
	file(t, filepath.Join(skills, "group", "deploy", "SKILL.md"), "# no frontmatter\n")
	file(t, filepath.Join(skills, ".hidden", "SKILL.md"), "---\ndescription: hidden\n---\n")

	want := []Entry{
		{Name: "group/deploy", Description: "no description — read its SKILL.md"},
		{Name: "hello", Description: "prove it works"},
	}
	if got := Skills(project); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestPersonasMayHoldMorePersonas(t *testing.T) {
	project := t.TempDir()
	personas := filepath.Join(project, ".personas")
	file(t, filepath.Join(personas, "writer", "PERSONA.md"), "---\ndescription: writes\n---\n")
	file(t, filepath.Join(personas, "writer", "terse", "PERSONA.md"), "---\ndescription: writes less\n---\n")

	want := []Entry{{Name: "writer", Description: "writes"}, {Name: "writer/terse", Description: "writes less"}}
	if got := Personas(project); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestAProjectWithNeitherFolderCarriesNothing(t *testing.T) {
	project := t.TempDir()
	if len(Skills(project)) != 0 || len(Personas(project)) != 0 {
		t.Error("found something in an empty project")
	}
}
