package rules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"quelefalta/internal/model"
)

func loadFixture(t *testing.T, name string) *model.Inventory {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "fixtures", name+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("leer fixture %s: %v", name, err)
	}
	var inv model.Inventory
	if err := json.Unmarshal(data, &inv); err != nil {
		t.Fatalf("parsear fixture %s: %v", name, err)
	}
	return &inv
}
