package tdms

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExample2(t *testing.T) {
	const epsilon = 2.220446049250313e-16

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
	assert.Equal(t, uint64(4096), sampleCount)

	{
		properties := tdmsFile.Root().Properties().Collect()
		assert.Equal(t, 1, len(properties))
		assert.Equal(t, "di", properties["name"])
	}
	{
		assert.Equal(t, 1, len(tdmsFile.Root().Children()))
		child0 := tdmsFile.Root().Children()[0]
		assert.Equal(t, "record - cDAQ1Mod9/line7", child0.Name())
		assert.Equal(t, 0, child0.Properties().Len())
		assert.Equal(t, 1, len(child0.Children()))
	}
	{
		var chunkNo int
		err = tdmsFile.ReadData(func(chunk Chunk) error {
			if chunkNo == 0 {
				assert.Equal(t, 1, len(chunk.Channels))

				assert.Equal(t, "/'record - cDAQ1Mod9/line7'/'cDAQ1Mod9/line7'", chunk.Channels[0].Path)
				assert.Equal(t, 4096, len(chunk.Channels[0].Samples))
				assert.Equal(t,
					[]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
					chunk.Channels[0].Samples[0:16],
					epsilon)
			}
			chunkNo++
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
