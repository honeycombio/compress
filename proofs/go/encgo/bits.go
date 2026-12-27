// Made by annotate.py from zstd. Do not edit.

package encgo

import "slices"

// bitWriter will write bits.
// First bit will be LSB of the first byte of output.
type bitWriter struct {
	bitContainer uint64
	nBits        uint8
	out          []byte
}

// cState contains the compression state of a stream.
type cState struct {
	state uint16
}

var bitMask16 = [32]uint16{
	0, 1, 3, 7, 0xF, 0x1F,
	0x3F, 0x7F, 0xFF, 0x1FF, 0x3FF, 0x7FF,
	0xFFF, 0x1FFF, 0x3FFF, 0x7FFF, 0xFFFF, 0xFFFF,
	0xFFFF, 0xFFFF, 0xFFFF, 0xFFFF, 0xFFFF, 0xFFFF,
	0xFFFF, 0xFFFF} /* up to 16 bits */

var bitMask32 = [32]uint32{
	0, 1, 3, 7, 0xF, 0x1F, 0x3F, 0x7F, 0xFF,
	0x1FF, 0x3FF, 0x7FF, 0xFFF, 0x1FFF, 0x3FFF, 0x7FFF, 0xFFFF,
	0x1ffff, 0x3ffff, 0x7FFFF, 0xfFFFF, 0x1fFFFF, 0x3fFFFF, 0x7fFFFF, 0xffFFFF,
	0x1ffFFFF, 0x3ffFFFF, 0x7ffFFFF, 0xfffFFFF, 0x1fffFFFF, 0x3fffFFFF, 0x7fffFFFF,
} // up to 32 bits

// addBits16NC will add up to 16 bits.
// It will not check if there is space for them,
// so the caller must ensure that it has flushed recently.
//
//lean:requires b != nil && clean(*b) && bits <= 16 && b.nBits+bits <= 64
//lean:ensures b != nil && clean(*b) && added(*old(b), *b, value, bits)
func (b *bitWriter) addBits16NC(value uint16, bits uint8) {
	b.bitContainer |= uint64(value&bitMask16[bits&31]) << (b.nBits & 63)
	b.nBits += bits
}

// addBits32NC will add up to 31 bits.
// It will not check if there is space for them,
// so the caller must ensure that it has flushed recently.
//
//lean:requires b != nil && clean(*b) && bits <= 31 && b.nBits+bits <= 64
//lean:ensures b != nil && clean(*b) && added32(*old(b), *b, value, bits)
func (b *bitWriter) addBits32NC(value uint32, bits uint8) {
	b.bitContainer |= uint64(value&bitMask32[bits&31]) << (b.nBits & 63)
	b.nBits += bits
}

// addBits16Clean will add up to 16 bits. value may not contain more set bits than indicated.
// It will not check if there is space for them, so the caller must ensure that it has flushed recently.
//
//lean:requires b != nil && clean(*b) && bits == 1 && value == 1 && b.nBits <= 63
//lean:ensures b != nil && clean(*b) && added(*old(b), *b, value, bits)
func (b *bitWriter) addBits16Clean(value uint16, bits uint8) {
	b.bitContainer |= uint64(value) << (b.nBits & 63)
	b.nBits += bits
}

// flush32 will flush out, so there are at least 32 bits available for writing.
//
//lean:requires b != nil && clean(*b) && b.nBits <= 63 && len(b.out) < 1<<40
//lean:ensures b != nil && clean(*b) && b.nBits <= 31 && moved(*old(b), *b)
func (b *bitWriter) flush32() {
	if b.nBits < 32 {
		return
	}
	b.out = append(b.out,
		byte(b.bitContainer),
		byte(b.bitContainer>>8),
		byte(b.bitContainer>>16),
		byte(b.bitContainer>>24))
	b.nBits -= 32
	b.bitContainer >>= 32
}

// flushAlign will flush remaining full bytes and align to next byte boundary.
//
//lean:requires b != nil && clean(*b) && len(b.out) < 1<<40
//lean:ensures b != nil && all(*old(b), b.out)
func (b *bitWriter) flushAlign() {
	nbBytes := (b.nBits + 7) >> 3
	//lean:invariant b != nil && b.bitContainer == old(b).bitContainer && aligning(*old(b), b.out, i) && i <= nbBytes
	//lean:decreases int(nbBytes) - int(i)
	for i := uint8(0); i < nbBytes; i++ {
		b.out = append(b.out, byte(b.bitContainer>>(i*8)))
	}
	b.nBits = 0
	b.bitContainer = 0
}

// close will write the alignment bit and write the final byte(s)
// to the output.
//
//lean:requires b != nil && clean(*b) && b.nBits <= 63 && len(b.out) < 1<<40
//lean:ensures b != nil && closed(*old(b), b.out)
func (b *bitWriter) close() {
	// End mark
	b.addBits16Clean(1, 1)
	// flush until next byte.
	b.flushAlign()
}

// reset and continue writing by appending to out.
//
//lean:requires b != nil
//lean:ensures b != nil && b.bitContainer == 0 && b.nBits == 0 && eq(b.out, out)
func (b *bitWriter) reset(out []byte) {
	b.bitContainer = 0
	b.nBits = 0
	b.out = slices.Clone(out)
}

// init will initialize the compression state to the first symbol of the stream.
//
//lean:requires c != nil && ct != nil && lands(ct.stateTable, first)
//lean:ensures c != nil && ct != nil && landed(old(ct).stateTable, ct.stateTable, first, c.state) && besides(*old(ct), *ct)
func (c *cState) init(ct *cTable, first symbolTransform) {
	if len(ct.stateTable) == 1 {
		// RLE
		ct.stateTable[0] = uint16(0)
		c.state = 0
		return
	}
	nbBitsOut := (first.deltaNbBits + (1 << 15)) >> 16
	im := int32((nbBitsOut << 16) - first.deltaNbBits)
	lu := (im >> nbBitsOut) + int32(first.deltaFindState)
	c.state = ct.stateTable[lu]
}

// flush will write the tablelog to the output and flush the remaining full bytes.
//
//lean:requires c != nil && bw != nil && clean(*bw) && bw.nBits <= 63 && tableLog <= 9 && len(bw.out) < 1<<39
//lean:ensures c != nil && bw != nil && clean(*bw) && bw.nBits <= 40 && flushed(*old(bw), *bw, old(c).state, tableLog)
func (c *cState) flush(bw *bitWriter, tableLog uint8) {
	bw.flush32()
	bw.addBits16NC(c.state, tableLog)
}

// setBits will set output bits for the transform.
// if nil is provided, the number of bits is equal to the index.
//
//lean:requires s != nil && len(s.ct.symbolTT) == 256 && 1 <= s.symbolLen && s.symbolLen <= 256 && (len(transform) == 0 || int(s.symbolLen) <= len(transform) && (!s.useRLE || int(s.rleVal) < len(transform)))
//lean:ensures s != nil && (old(s).reUsed || old(s).preDefined ==> equal(*old(s), *s)) && (!old(s).reUsed && !old(s).preDefined ==> otherwise(*old(s), *s) && extras(*old(s), *s, old(transform))) && eq(old(transform), transform)
func (s *fseEncoder) setBits(transform []byte) {
	if s.reUsed || s.preDefined {
		return
	}
	if s.useRLE {
		if len(transform) == 0 {
			s.ct.symbolTT[s.rleVal].outBits = s.rleVal
			s.maxBits = s.rleVal
			return
		}
		s.maxBits = transform[s.rleVal]
		s.ct.symbolTT[s.rleVal].outBits = s.maxBits
		return
	}
	if len(transform) == 0 {
		//lean:invariant s != nil && otherwise(*old(s), *s) && s.maxBits == old(s).maxBits && extra(*old(s), *s, transform, i)
		for i := range int(s.symbolLen) {
			s.ct.symbolTT[i].outBits = uint8(i)
		}
		s.maxBits = uint8(s.symbolLen - 1)
		return
	}
	s.maxBits = 0
	//lean:invariant s != nil && otherwise(*old(s), *s) && extra(*old(s), *s, transform, i)
	for i := range int(s.symbolLen) {
		v := transform[i]
		s.ct.symbolTT[i].outBits = v
		if v > s.maxBits {
			// We could assume bits always going up, but we play safe.
			s.maxBits = v
		}
	}
}
