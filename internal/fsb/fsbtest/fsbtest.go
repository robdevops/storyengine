// Package fsbtest makes FSB5 sound clips for tests, of invented bytes in
// place of sound.
package fsbtest

import "encoding/binary"

// Setup is the CRC-32 of a setup header package fsb has.
const Setup = 0x61f44196

// Clip is an FSB5 container of one mono Vorbis sound at 44.1 kHz, of
// samples samples, its setup header the one of that CRC-32, and its
// packets as they are given.
func Clip(setup uint32, samples int, packets ...[]byte) []byte {
	le := binary.LittleEndian
	var data []byte
	for _, p := range packets {
		data = append(le.AppendUint16(data, uint16(len(p))), p...)
	}
	data = append(data, 0, 0) // no more packets
	head := le.AppendUint64(nil, 1|8<<1|uint64(samples)<<34)
	head = le.AppendUint32(head, 1|2<<1|3<<25) // a chunk of another kind, two bytes, and more after it
	head = append(head, 7, 7)
	head = le.AppendUint32(head, 4<<1|11<<25)
	head = le.AppendUint32(head, setup)
	b := []byte("FSB5")
	header := []int{
		1, // version
		1, // how many sounds
		len(head),
		0, // no names
		len(data),
		15, // Vorbis
	}
	for _, n := range header {
		b = le.AppendUint32(b, uint32(n))
	}
	b = append(b, make([]byte, 60-len(b))...)
	return append(append(b, head...), data...)
}

// Packets are n packets of long blocks, each of size bytes: 1024 samples
// each but the first.
func Packets(n, size int) [][]byte {
	out := make([][]byte, n)
	for i := range out {
		p := make([]byte, size)
		for j := range p {
			p[j] = byte(i + j)
		}
		p[0] = 2 // the long blocks' mode
		out[i] = p
	}
	return out
}
