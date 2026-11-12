package ui

import (
	"encoding/binary"
	"fmt"
	"fyne.io/fyne/v2"
	"os"
)

// Fyne's painter accepts a single SFNT face. Extract the first face from a
// Windows TTC in memory, preserving vector outlines rather than bitmap glyphs.
func loadFont(file string) (fyne.Resource, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	data, err = singleFace(data)
	if err != nil {
		return nil, err
	}
	return fyne.NewStaticResource(file+".ttf", data), nil
}
func singleFace(data []byte) ([]byte, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("invalid font")
	}
	if string(data[:4]) != "ttcf" {
		return data, nil
	}
	if len(data) < 16 {
		return nil, fmt.Errorf("invalid collection")
	}
	offset := int(binary.BigEndian.Uint32(data[12:16]))
	if offset < 0 || offset+12 > len(data) {
		return nil, fmt.Errorf("invalid font offset")
	}
	count := int(binary.BigEndian.Uint16(data[offset+4 : offset+6]))
	end := offset + 12 + 16*count
	if end > len(data) {
		return nil, fmt.Errorf("invalid font tables")
	}
	out := append([]byte(nil), data[offset:end]...)
	head := 0
	for i := 0; i < count; i++ {
		entry := 12 + i*16
		old := int(binary.BigEndian.Uint32(out[entry+8 : entry+12]))
		size := int(binary.BigEndian.Uint32(out[entry+12 : entry+16]))
		if old < 0 || size < 0 || old > len(data)-size {
			return nil, fmt.Errorf("invalid font table")
		}
		start := len(out)
		binary.BigEndian.PutUint32(out[entry+8:entry+12], uint32(start))
		out = append(out, data[old:old+size]...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
		if string(out[entry:entry+4]) == "head" && size >= 12 {
			head = start
		}
	}
	if head > 0 {
		binary.BigEndian.PutUint32(out[head+8:head+12], 0)
		var sum uint32
		for i := 0; i < len(out); i += 4 {
			sum += binary.BigEndian.Uint32(out[i : i+4])
		}
		binary.BigEndian.PutUint32(out[head+8:head+12], 0xb1b0afba-sum)
	}
	return out, nil
}
