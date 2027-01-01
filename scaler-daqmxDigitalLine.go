package tdms

import (
	"fmt"
	"io"
)

type DAQmxDigitalLineScaler struct {
	dataType           DataType
	rawBufferIndex     uint32
	rawBitOffset       uint32
	sampleFormatBitmap uint8
	scaleId            uint32
}

func ReadDAQmxDigitalLineScaler(r io.Reader, valueReader *ValueReader) (*DAQmxDigitalLineScaler, error) {
	var scaler DAQmxDigitalLineScaler
	var err error
	scaler.dataType, err = valueReader.ReadDAQmxDataType(r)
	if err != nil {
		return nil, err
	}
	scaler.rawBufferIndex, err = valueReader.ReadU32(r)
	if err != nil {
		return nil, err
	}
	scaler.rawBitOffset, err = valueReader.ReadU32(r)
	if err != nil {
		return nil, err
	}
	scaler.sampleFormatBitmap, err = valueReader.ReadU8(r)
	if err != nil {
		return nil, err
	}
	scaler.scaleId, err = valueReader.ReadU32(r)
	if err != nil {
		return nil, err
	}
	return &scaler, nil
}

func (scaler *DAQmxDigitalLineScaler) ScaleId() uint32 {
	return scaler.scaleId
}

func (scaler *DAQmxDigitalLineScaler) Scale(v any) (float64, error) {
	return 0, fmt.Errorf("DAQmxDigitalLineScaler.Scale not implemented")
}

func (scaler *DAQmxDigitalLineScaler) ReadFromBuffer(vr *ValueReader, buffers [][]byte) (any, error) {
	return 0, fmt.Errorf("DAQmxDigitalLineScaler.ReadFromBuffer not implemented")
}
