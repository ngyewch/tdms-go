package tdms

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExample1(t *testing.T) {
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	assetDir := filepath.Join(userHomeDir, "tdms")
	assetPath := filepath.Join(assetDir, "rawdata", "2025-12-10_15.25.55", "acoustics", "2025-12-10_15.26.09_T003_acoustic.tdms")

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

	{
		properties := tdmsFile.Root().Properties().Collect()
		assert.Equal(t, 1, len(properties))
		assert.Equal(t, "2025-12-10_15.26.09_T003_acoustic", properties["name"])
	}
	{
		assert.Equal(t, 1, len(tdmsFile.Root().Children()))
		child0 := tdmsFile.Root().Children()[0]
		assert.Equal(t, "record", child0.Name())
		assert.Equal(t, 0, child0.Properties().Len())
		assert.Equal(t, 16, len(child0.Children()))

		channel0 := child0.GetChildByName("cDAQ1Mod1/ai0")
		if assert.NotNil(t, channel0) {
			assert.Equal(t, "cDAQ1Mod1/ai0", channel0.Name())
			assert.Equal(t, 13, channel0.Properties().Len())
		}
	}
	{
		var chunkNo int
		err = tdmsFile.ReadData(func(chunk Chunk) error {
			if chunkNo == 0 {
				assert.Equal(t, 16, len(chunk.Channels))

				const epsilon = 2.220446049250313e-16

				assert.Equal(t, "/'record'/'cDAQ1Mod1/ai0'", chunk.Channels[0].Path)
				assert.Equal(t, 63488, len(chunk.Channels[0].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.04785672500000001, 0.10962727100000001, 0.027158741000000004, 0.029099177, 0.11577198500000002, 0.09507400100000002, -0.09832278700000001, -0.20116589500000004, -0.057250225, 0.019720403, -0.050458699, -0.023292595000000003, 0.07243558100000001, 0.05400143900000001, -0.08182908100000001, -0.093795103},
					chunk.Channels[0].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod1/ai1'", chunk.Channels[1].Path)
				assert.Equal(t, 63488, len(chunk.Channels[1].Samples))
				assert.InEpsilonSlice(t,
					[]float64{-0.0043518129999999995, 0.0008251309999999998, -0.0059696079999999995, 0.014738168000000001, 0.0053549570000000005, 0.015385286, 0.016355963, 0.012473254999999999, 0.016355963, 0.007296311, 0.006649193, -0.008558080000000001, 0.00114869, 0.00114869, 0.01409105, 0.015385286},
					chunk.Channels[1].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod1/ai2'", chunk.Channels[2].Path)
				assert.Equal(t, 63488, len(chunk.Channels[2].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.011642709, 0.012612909, 0.012289509, 0.011966109, 0.010025709, 0.010349109, 0.010349109, 0.010672509, 0.011966109, 0.011319309, 0.010025709, 0.010672509, 0.010995909, 0.011642709, 0.010995909, 0.009378909000000001},
					chunk.Channels[2].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod1/ai3'", chunk.Channels[3].Path)
				assert.Equal(t, 63488, len(chunk.Channels[3].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.006521555, 0.007491947, 0.008138875000000002, 0.008462339000000001, 0.007491947, 0.008138875000000002, 0.007168483000000001, 0.006198091, 0.005874627, 0.007491947, 0.007815411000000001, 0.007815411000000001, 0.007815411000000001, 0.006845019, 0.007168483000000001, 0.007168483000000001},
					chunk.Channels[3].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod2/ai0'", chunk.Channels[4].Path)
				assert.Equal(t, 63488, len(chunk.Channels[4].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.017666873, 0.017666873, 0.017020211, 0.017343542, 0.017020211, 0.017020211, 0.01669688, 0.017343542, 0.017020211, 0.01669688, 0.017343542, 0.017666873, 0.017343542, 0.01669688, 0.016373549, 0.01669688},
					chunk.Channels[4].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod2/ai1'", chunk.Channels[5].Path)
				assert.Equal(t, 63488, len(chunk.Channels[5].Samples))
				assert.InEpsilonSlice(t,
					[]float64{-0.000497865, -0.0037336050000000005, -0.0034100310000000004, 0.00014928300000000005, -0.001792161, -0.004380753, -0.004057179, -0.000497865, -0.00017429099999999998, -0.0030864570000000003, -0.002439309, -0.001792161, -0.001468587, -0.0027628830000000003, -0.004704327, -0.0027628830000000003},
					chunk.Channels[5].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod2/ai2'", chunk.Channels[6].Path)
				assert.Equal(t, 63488, len(chunk.Channels[6].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.014173918, 0.014497416, 0.014497416, 0.014173918, 0.012879926000000002, 0.01385042, 0.014820914000000001, 0.014173918, 0.01385042, 0.01385042, 0.01385042, 0.012879926000000002, 0.014173918, 0.015467910000000001, 0.015467910000000001, 0.014173918},
					chunk.Channels[6].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod2/ai3'", chunk.Channels[7].Path)
				assert.Equal(t, 63488, len(chunk.Channels[7].Samples))
				assert.InEpsilonSlice(t,
					[]float64{-0.004586513, 0.07593958900000002, -0.073470287, -0.037573109, 0.11474734900000001, 0.06462065900000001, -0.241637247, -0.361617905, -0.124243773, -0.059240775, -0.188923373, -0.123920375, 0.012230183000000002, -0.047275049000000006, -0.264921903, -0.242284043},
					chunk.Channels[7].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod3/ai0'", chunk.Channels[8].Path)
				assert.Equal(t, 63488, len(chunk.Channels[8].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.012094176000000002, 0.011770819000000002, 0.011447462000000002, 0.013710961, 0.013387604, 0.011447462000000002, 0.009830677000000001, 0.012417533000000001, 0.014034318, 0.011447462000000002, 0.011124105, 0.011770819000000002, 0.011447462000000002, 0.008537249, 0.008537249, 0.012417533000000001},
					chunk.Channels[8].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod3/ai1'", chunk.Channels[9].Path)
				assert.Equal(t, 63488, len(chunk.Channels[9].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.005551882, 0.00490471, 0.004581124, 0.006199054, 0.00490471, 0.003933952, 0.004257538, 0.005875468, 0.005228296, 0.00490471, 0.005551882, 0.005228296, 0.005228296, 0.005551882, 0.00490471, 0.004257538},
					chunk.Channels[9].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod3/ai2'", chunk.Channels[10].Path)
				assert.Equal(t, 63488, len(chunk.Channels[10].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.018612553, 0.016996063000000002, 0.016026169, 0.018289255, 0.018289255, 0.017319361000000002, 0.016996063000000002, 0.018289255, 0.018935851, 0.017319361000000002, 0.016996063000000002, 0.016026169, 0.016672765000000003, 0.018612553, 0.018289255, 0.017965957},
					chunk.Channels[10].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod3/ai3'", chunk.Channels[11].Path)
				assert.Equal(t, 63488, len(chunk.Channels[11].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.015889063, 0.015565597000000002, 0.013948267000000002, 0.014918665, 0.015889063, 0.016535994999999998, 0.015242131, 0.013624801, 0.014595199000000001, 0.017182927, 0.016535994999999998, 0.014271733, 0.014595199000000001, 0.014271733, 0.014271733, 0.015565597000000002},
					chunk.Channels[11].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod4/ai0'", chunk.Channels[12].Path)
				assert.Equal(t, 63488, len(chunk.Channels[12].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.004631978, 0.003661577, 0.002044242, 0.003985044, 0.003661577, 0.003014643, 0.003014643, 0.004308511, 0.00333811, 0.002691176, 0.003985044, 0.005278912, 0.005602379, 0.004308511, 0.004955445, 0.004955445},
					chunk.Channels[12].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod4/ai1'", chunk.Channels[13].Path)
				assert.Equal(t, 63488, len(chunk.Channels[13].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.004025121, 0.0027306889999999997, 0.001436257, 0.002407081, 0.003054297, 0.004348729, 0.002407081, 0.001112649, 0.0027306889999999997, 0.003054297, 0.004348729, 0.004995945, 0.003701513, 0.003054297, 0.004348729, 0.004348729},
					chunk.Channels[13].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod4/ai2'", chunk.Channels[14].Path)
				assert.Equal(t, 63488, len(chunk.Channels[14].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.002933787, 0.004550882000000001, 0.002286949, 0.0035806250000000005, 0.004874301000000001, 0.004874301000000001, 0.0039040440000000006, 0.004227463000000001, 0.004227463000000001, 0.0039040440000000006, 0.004227463000000001, 0.0039040440000000006, 0.004227463000000001, 0.0032572060000000003, 0.002286949, 0.002610368},
					chunk.Channels[14].Samples[0:16],
					epsilon)

				assert.Equal(t, "/'record'/'cDAQ1Mod4/ai3'", chunk.Channels[15].Path)
				assert.Equal(t, 63488, len(chunk.Channels[15].Samples))
				assert.InEpsilonSlice(t,
					[]float64{0.016787018, 0.016787018, 0.016463704, 0.018080274, 0.016463704, 0.015170448000000001, 0.01614039, 0.018080274, 0.016787018, 0.014847134, 0.015493762000000001, 0.017110332, 0.016463704, 0.015170448000000001, 0.015817076, 0.01614039},
					chunk.Channels[15].Samples[0:16],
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
