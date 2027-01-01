package tdms

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExample2(t *testing.T) {
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	assetDir := filepath.Join(userHomeDir, "tdms")
	assetPath := filepath.Join(assetDir, "di", "20261228-164557", "di.tdms")

	tdmsFile, err := OpenFile(assetPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func(tdmsFile *File) {
		_ = tdmsFile.Close()
	}(tdmsFile)

	sampleCount, err := tdmsFile.GetSampleCount()
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, uint64(253952), sampleCount)
}
