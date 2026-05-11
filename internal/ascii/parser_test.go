package ascii

import (
	"testing"
)

func TestLoadBanner(t *testing.T) {
	banner, err := LoadBanner("../../banners/standard.txt")	

if err != nil {
	t.Fatalf("unexpected error loading banner: %v", err)
}

if len(banner) == 0 {
	t.Fatal("banner map is empty")
}

if _,ok := banner['A']; !ok {
	t.Fatal("character A not found in banner")
}

}
func TestLoadBanner_FileNotFound(t *testing.T) {
	_, err := LoadBanner("fake.txt")

	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}
