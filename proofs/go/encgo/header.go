// Made by annotate.py from zstd. Do not edit.

package encgo

import (
	"math"
	"math/bits"
)

type blockType uint8

type literalsBlockType uint8

type blockHeader uint32

type literalsHeader uint64

// setLast sets the 'last' indicator on a block.
//
//lean:requires h != nil
//lean:ensures h != nil && lastSet(*old(h), *h, b)
func (h *blockHeader) setLast(b bool) {
	if b {
		*h = *h | 1
	} else {
		const mask = (1 << 24) - 2
		*h = *h & mask
	}
}

// setSize will store the compressed size of a block.
//
//lean:requires h != nil && v < 1<<21
//lean:ensures h != nil && sizeSet(*old(h), *h, v)
func (h *blockHeader) setSize(v uint32) {
	const mask = 7
	*h = (*h)&mask | blockHeader(v<<3)
}

// setType sets the block type.
//
//lean:requires h != nil && t < 4
//lean:ensures h != nil && typeSet(*old(h), *h, t)
func (h *blockHeader) setType(t blockType) {
	const mask = 1 | (((1 << 24) - 1) ^ 7)
	*h = (*h & mask) | blockHeader(t<<1)
}

// appendTo will append the block header to a slice.
//
//lean:requires len(b) < 1<<45
//lean:ensures behind(b, result, h)
func (h blockHeader) appendTo(b []byte) []byte {
	return append(b, uint8(h), uint8(h>>8), uint8(h>>16))
}

// setType can be used to set the type of literal block.
//
//lean:requires h != nil && t < 4
//lean:ensures h != nil && kind(*old(h), *h, t)
func (h *literalsHeader) setType(t literalsBlockType) {
	const mask = math.MaxUint64 - 3
	*h = (*h & mask) | literalsHeader(t)
}

// setSize can be used to set a single size, for uncompressed and RLE content.
//
//lean:requires h != nil && 0 <= regenLen && regenLen < 1<<19
//lean:ensures h != nil && rawSized(*old(h), *h, regenLen)
func (h *literalsHeader) setSize(regenLen int) {
	inBits := bits.Len32(uint32(regenLen))
	// Only retain 2 bits
	const mask = 3
	lh := uint64(*h & mask)
	switch {
	case inBits < 5:
		lh |= (uint64(regenLen) << 3) | (1 << 60)
	case inBits < 12:
		lh |= (1 << 2) | (uint64(regenLen) << 4) | (2 << 60)
	case inBits < 20:
		lh |= (3 << 2) | (uint64(regenLen) << 4) | (3 << 60)
	default:
		panic("internal error: block too big")
	}
	*h = literalsHeader(lh)
}

// setSizes will set the size of a compressed literals section and the input length.
//
//lean:requires h != nil && 0 <= compLen && compLen < 1<<18 && 0 <= inLen && inLen < 1<<18 && (single ==> compLen < 1024 && inLen < 1024)
//lean:ensures h != nil && packSized(*old(h), *h, compLen, inLen, single)
func (h *literalsHeader) setSizes(compLen, inLen int, single bool) {
	compBits, inBits := bits.Len32(uint32(compLen)), bits.Len32(uint32(inLen))
	// Only retain 2 bits
	const mask = 3
	lh := uint64(*h & mask)
	switch {
	case compBits <= 10 && inBits <= 10:
		if !single {
			lh |= 1 << 2
		}
		lh |= (uint64(inLen) << 4) | (uint64(compLen) << (10 + 4)) | (3 << 60)
	case compBits <= 14 && inBits <= 14:
		lh |= (2 << 2) | (uint64(inLen) << 4) | (uint64(compLen) << (14 + 4)) | (4 << 60)
		if single {
			panic("single stream used with more than 10 bits length.")
		}
	case compBits <= 18 && inBits <= 18:
		lh |= (3 << 2) | (uint64(inLen) << 4) | (uint64(compLen) << (18 + 4)) | (5 << 60)
		if single {
			panic("single stream used with more than 10 bits length.")
		}
	default:
		panic("internal error: block too big")
	}
	*h = literalsHeader(lh)
}

// appendTo will append the literals header to a byte slice.
//
//lean:requires counted(h) && len(b) < 1<<45
//lean:ensures follows(b, result, h)
func (h literalsHeader) appendTo(b []byte) []byte {
	size := uint8(h >> 60)
	switch size {
	case 1:
		b = append(b, uint8(h))
	case 2:
		b = append(b, uint8(h), uint8(h>>8))
	case 3:
		b = append(b, uint8(h), uint8(h>>8), uint8(h>>16))
	case 4:
		b = append(b, uint8(h), uint8(h>>8), uint8(h>>16), uint8(h>>24))
	case 5:
		b = append(b, uint8(h), uint8(h>>8), uint8(h>>16), uint8(h>>24), uint8(h>>32))
	default:
		panic("internal error: literalsHeader has invalid size")
	}
	return b
}

// size returns the output size with currently set values.
//
//lean:requires true
//lean:ensures long(h, result)
func (h literalsHeader) size() int {
	return int(h >> 60)
}
