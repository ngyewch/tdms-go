package tdms

import (
	"bytes"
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
	if scaler.rawBufferIndex >= uint32(len(buffers)) {
		return nil, fmt.Errorf("buffer index out of range")
	}
	buffer := buffers[scaler.rawBufferIndex]
	bitOffset := scaler.rawBitOffset % 8
	bitMask := 1 << bitOffset
	v, err := vr.ReadValueForDataType(bytes.NewReader(buffer), scaler.dataType)
	if err != nil {
		return nil, err
	}
	u8, ok := v.(uint8)
	if !ok {
		return nil, fmt.Errorf("value is not uint8 [%T]", v)
	}
	u8 &= uint8(bitMask)
	u8 >>= bitMask
	return u8, nil
}
