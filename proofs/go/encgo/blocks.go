// Made by annotate.py from zstd. Do not edit.

package encgo

import "slices"

const (
	blockTypeRaw blockType = iota
	blockTypeRLE
	blockTypeCompressed
	blockTypeReserved
)

// encodeLits can be used if the block is only litLen.
//
//lean:requires b != nil && 0 <= b.dictMargin && b.dictMargin < 1<<16 && len(output) < 1<<36 && len(lits) <= 1<<17
//lean:requires litEnc != nil && huffReady(*litEnc) && (dictLitEnc != nil ==> huffReady(*dictLitEnc))
//lean:ensures failed == nil && b != nil && *b == *old(b) && len(result) <= len(old(output))+len(lits)+3
//lean:ensures litEnc != nil && huffReady(*litEnc) && (dictLitEnc != nil ==> huffEqual(*old(dictLitEnc), *dictLitEnc)) && eq(old(lits), lits)
//lean:ensures alone(b.last, *old(litEnc), old(dictLitEnc), *litEnc, used, old(lits), old(output), result)
func (b *blockEnc) encodeLits(output, lits []byte, raw bool, litEnc, dictLitEnc *huff0Scratch) (result []byte, used bool, failed error) {
	result = slices.Clone(output)
	var bh blockHeader
	bh.setLast(b.last)
	bh.setSize(uint32(len(lits)))
	b.setLitOptions(litEnc)

	// Don't compress extremely small blocks
	tiny := len(lits) < 8 || (len(lits) < 32 && dictLitEnc == nil)
	if b.highRatio {
		tiny = len(lits) < b.minHuffLits()
	}
	if tiny || raw {
		bh.setType(blockTypeRaw)
		result = bh.appendTo(result)
		result = append(result, lits...)
		return result, used, nil
	}

	var (
		out            []byte
		reUsed, single bool
		err            error
	)
	if dictLitEnc != nil {
		litEnc.TransferCTable(dictLitEnc)
		litEnc.Reuse = huff0ReusePolicyAllow
		litEnc.ReuseMargin = b.dictMargin
		used = true
	}
	if len(lits) >= 1024 {
		// Use 4 Streams.
		packed, again, bad := huff0Compress4X(lits, litEnc)
		out, reUsed, err = slices.Clone(packed), again, bad
	} else if len(lits) >= b.minHuffLits() {
		// Use 1 stream
		single = true
		packed, again, bad := huff0Compress1X(lits, litEnc)
		out, reUsed, err = slices.Clone(packed), again, bad
	} else {
		err = huff0ErrIncompressible
	}
	if err == nil && len(out)+5 >= len(lits) {
		// If we are close, we may still be worse than raw: the header takes
		// up to 5 bytes, and the block 1 more for the sequence count.
		var lh literalsHeader
		lh.setSizes(len(out), len(lits), single)
		if len(out)+lh.size() >= len(lits) {
			err = huff0ErrIncompressible
			b.dropUnwrittenTable(litEnc, reUsed)
		}
	}
	switch {
	case err == huff0ErrIncompressible:
		bh.setType(blockTypeRaw)
		result = bh.appendTo(result)
		result = append(result, lits...)
		return result, used, nil
	case err == huff0ErrUseRLE:
		bh.setType(blockTypeRLE)
		result = bh.appendTo(result)
		result = append(result, lits[0])
		return result, used, nil
	case err == nil:
	default:
		return result, used, err
	}
	// Compressed...
	// Now, allow reuse
	litEnc.Reuse = huff0ReusePolicyAllow
	bh.setType(blockTypeCompressed)
	var lh literalsHeader
	if reUsed {
		lh.setType(literalsBlockTreeless)
	} else {
		lh.setType(literalsBlockCompressed)
	}
	// Set sizes
	lh.setSizes(len(out), len(lits), single)
	bh.setSize(uint32(len(out) + lh.size() + 1))

	// Write block headers.
	result = bh.appendTo(result)
	result = lh.appendTo(result)
	// Add compressed data.
	result = append(result, out...)
	// No sequences.
	result = append(result, 0)
	return result, used, nil
}

// encodeRaw can be used to set the output to a raw representation of supplied bytes.
//
//lean:requires b != nil && len(dst) < 1<<36 && len(src) < 1<<21
//lean:ensures b != nil && *b == *old(b) && eq(old(src), src) && copied(b.last, old(src), old(dst), result)
func (b *blockEnc) encodeRawTo(dst, src []byte) []byte {
	var bh blockHeader
	bh.setLast(b.last)
	bh.setSize(uint32(len(src)))
	bh.setType(blockTypeRaw)
	dst = bh.appendTo(dst)
	dst = append(dst, src...)
	return dst
}

// encodeRLE will encode an RLE block.
//
//lean:requires b != nil && len(output) < 1<<36 && length < 1<<21
//lean:ensures b != nil && *b == *old(b) && repeated(b.last, val, length, old(output), result)
func (b *blockEnc) encodeRLE(output []byte, val byte, length uint32) (result []byte) {
	result = slices.Clone(output)
	var bh blockHeader
	bh.setLast(b.last)
	bh.setSize(length)
	bh.setType(blockTypeRLE)
	result = bh.appendTo(result)
	result = append(result, val)
	return result
}
