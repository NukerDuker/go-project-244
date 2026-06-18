package parsers

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func ParseFiles(cont1 []byte, cont2 []byte, path1 string, path2 string) (map[string]any, map[string]any, error) {
	ext1 := filepath.Ext(path1)
	ext2 := filepath.Ext(path2)
	parsed1, err := parse(cont1, ext1)
	if err != nil {
		return nil, nil, err
	}
	parsed2, err := parse(cont2, ext2)
	if err != nil {
		return nil, nil, err
	}
	return parsed1, parsed2, nil
}

func parse(content []byte, ext string) (map[string]any, error) {
	result := make(map[string]any)
	switch ext {
	case ".json":
		err := json.Unmarshal(content, &result)
		if err != nil {
			return nil, err
		}
	case ".yaml", ".yml":
		err := yaml.Unmarshal(content, &result)
		if err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported file format: %s", ext)
	}
	return result, nil
}
