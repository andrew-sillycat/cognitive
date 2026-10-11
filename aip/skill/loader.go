package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadPacks 从目录加载所有 *.yaml 技能规格。
func LoadPacks(dir string) (map[string]*SkillPack, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read skill_packs dir %s: %w", dir, err)
	}

	packs := make(map[string]*SkillPack)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		pack, err := loadPack(path)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", path, err)
		}
		if pack.ID == "" {
			return nil, fmt.Errorf("pack %s: missing id", path)
		}
		packs[pack.ID] = pack
	}
	return packs, nil
}

func loadPack(path string) (*SkillPack, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var pack SkillPack
	if err := yaml.Unmarshal(data, &pack); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	return &pack, nil
}
