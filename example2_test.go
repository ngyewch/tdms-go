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

				assert.Equal(t, "/'record'/'cDAQ1Mod1/ai0'", chunk.Channels[0].Path)
				assert.Equal(t, 63488, len(chunk.Channels[0].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.04785672500000001, 0.10962727100000001, 0.027158741000000004, 0.029099177, 0.11577198500000002, 0.09507400100000002, -0.09832278700000001, -0.20116589500000004, -0.057250225, 0.019720403, -0.050458699, -0.023292595000000003, 0.07243558100000001, 0.05400143900000001, -0.08182908100000001, -0.093795103},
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
