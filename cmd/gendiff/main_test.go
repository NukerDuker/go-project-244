package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunCLI_HelpFlagTest(t *testing.T) {
	tests := []struct {
		name     string
		argument string
	}{
		{name: "short help flag", argument: "-h"},
		{name: "long help flag", argument: "--help"},
	}
	for _, tt := range tests {
		var buf bytes.Buffer
		err := RunCLI(context.Background(), []string{"gendiff", tt.argument}, &buf)
		require.NoError(t, err, "Unexpected error in test")
		require.Contains(
			t,
			buf.String(),
			"--help, -h                  show help",
			"Output should contains help flag msg")
		require.Contains(
			t,
			buf.String(),
			"--format string, -f string  output format (default: \"stylish\")",
			"Output should contains format flag msg")
	}
}

func TestRunCLI_Success(t *testing.T) {
	expected := `{
  - follow: false
    host: hexlet.io
  - proxy: 123.234.53.22
  - timeout: 50
  + timeout: 20
  + verbose: true
}
`

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "default format",
			args: []string{"gendiff", "../../testdata/file1.json", "../../testdata/file2.json"},
		},
		{
			name: "short format flag",
			args: []string{"gendiff", "-f", "stylish", "../../testdata/file1.json", "../../testdata/file2.json"},
		},
		{
			name: "long format flag",
			args: []string{"gendiff", "--format", "stylish", "../../testdata/file1.json", "../../testdata/file2.json"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := RunCLI(context.Background(), tt.args, &buf)
			require.NoError(t, err)
			require.Equal(t, expected, buf.String())
		})
	}
}

func TestArgumentsCount_positive(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "one argument passed", args: []string{"gendiff", "some/path/1"}},
		{name: "zero argument passed", args: []string{"gendiff"}},
	}
	var buf bytes.Buffer
	for _, tt := range tests {
		actualErr := RunCLI(context.Background(), tt.args, &buf)
		expErr := fmt.Errorf("gendiff needs two arguments to compare files, actual arguments number: %d",
			len(tt.args)-1)
		require.Errorf(t, actualErr, "test should produce an error")
		require.Equal(t, expErr, actualErr, "error should be equal to expected error")
	}
}

type errorWriter struct{}

func (errorWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestRunCLI_ReturnsWriterError(t *testing.T) {
	err := RunCLI(
		context.Background(),
		[]string{"gendiff", "../../testdata/file1.json", "../../testdata/file2.json"},
		errorWriter{},
	)

	require.EqualError(t, err, "write failed")
}
