package tdms

import (
	"fmt"
	"io"
)

type DefaultRawDataIndex struct {
	DataType         DataType
	ArrayDimension   uint32
	ChunkSize        uint64
	TotalSizeInBytes uint64
}

func (index *DefaultRawDataIndex) GetDataType() DataType {
	return index.DataType
}

func (index *DefaultRawDataIndex) GetArrayDimension() uint32 {
	return index.ArrayDimension
}

func (index *DefaultRawDataIndex) GetChunkSize() uint64 {
	return index.ChunkSize
}

func (index *DefaultRawDataIndex) GetTotalSizeInBytes() uint64 {
	if index.TotalSizeInBytes > 0 {
		return index.TotalSizeInBytes
	}
	return uint64(index.DataType.SizeInBytes()) * uint64(index.ArrayDimension) * index.ChunkSize
}

func (index *DefaultRawDataIndex) PopulateScalers(scalers []Scaler) {
	// do nothing
}

func (index *DefaultRawDataIndex) CheckCompatibility(rawDataIndex RawDataIndex) error {
	switch rawDataIndex.(type) {
	case *DefaultRawDataIndex:
		return nil
	default:
		return fmt.Errorf("incompatible raw data indexes [%T vs %T]", index, rawDataIndex)
	}
}

func ReadDefaultRawDataIndex(r io.Reader, valueReader *ValueReader) (*DefaultRawDataIndex, error) {
	var defaultRawDataIndex DefaultRawDataIndex
	var err error
	defaultRawDataIndex.DataType, err = valueReader.ReadDataType(r)
	if err != nil {
		return nil, err
	}
	defaultRawDataIndex.ArrayDimension, err = valueReader.ReadU32(r)
	if err != nil {
		return nil, err
	}
	defaultRawDataIndex.ChunkSize, err = valueReader.ReadU64(r)
	if err != nil {
		return nil, err
	}
	// TODO confirm
	if defaultRawDataIndex.DataType.SizeInBytes() <= 0 {
		defaultRawDataIndex.TotalSizeInBytes, err = valueReader.ReadU64(r)
		if err != nil {
			return nil, err
		}
	}
	return &defaultRawDataIndex, nil
}
