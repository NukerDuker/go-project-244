package code

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadPath_positive(t *testing.T) {
	expRes := "{\n  - follow: false\n    host: hexlet.io\n  - proxy: 123.234.53.22\n  - timeout: 50\n  + timeout: 20\n  + verbose: true\n}"
	result, err := GenDiff("../testdata/file1.json", "../testdata/file2.json", "stylish")
	require.NoError(t, err, "Test should be positive")
	require.Equal(t, expRes, result)
}

func TestReadYaml_positive(t *testing.T) {
	expRes := "{\n    host: localhost\n  - login: gendalf\n  + login: admin\n  - password: flyFools\n  + password: 12345\n    path: /some/path\n}"
	result, err := GenDiff("../testdata/yamlTest1.yml", "../testdata/yamlTest2.yaml", "stylish")
	require.NoError(t, err, "Test should be positive")
	require.Equal(t, expRes, result)
}

func TestReadPath_Error(t *testing.T) {
	result, err := GenDiff("wrong/path/yamlTest1.yml", "testdata/yamlTest2.yaml", "stylish")
	require.Error(t, err, "Test should produce an error")
	require.Contains(t, err.Error(), "no such file or directory", "wrong error message")
	require.Equal(t, "", result, "result should be empty string")
}
