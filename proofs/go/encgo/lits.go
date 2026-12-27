// Made by annotate.py from zstd. Do not edit.

package encgo

import (
	"errors"
	"slices"
)

const maxSymbolValue = 255

var (
	huff0ErrIncompressible = errors.New("input is not compressible")
	huff0ErrUseRLE         = errors.New("input is single value repeated")
)

type huff0ReusePolicy uint8

const (
	// huff0ReusePolicyAllow will allow reuse if it produces smaller output.
	huff0ReusePolicyAllow huff0ReusePolicy = iota

	// huff0ReusePolicyPrefer will re-use aggressively if possible.
	// This will not check if a new table will produce smaller output,
	// except if the current table is impossible to use or
	// compressed output is bigger than input.
	huff0ReusePolicyPrefer

	// huff0ReusePolicyNone will disable re-use of tables.
	// This is slightly faster than huff0ReusePolicyAllow but may produce larger output.
	huff0ReusePolicyNone

	// huff0ReusePolicyMust must allow reuse and produce smaller output.
	huff0ReusePolicyMust
)

type huff0cTableEntry struct {
	val   uint16
	nBits uint8
	// We have 8 bits extra
}

type huff0cTable []huff0cTableEntry

// huff0Scratch has the fields of huff0's Scratch that Compress1X and Compress4X use.
type huff0Scratch struct {
	count          [maxSymbolValue + 1]uint32
	Out            []byte
	OutTable       []byte
	OutData        []byte
	srcLen         int
	TableLog       uint8
	Reuse          huff0ReusePolicy
	WantLogLess    uint8
	OptimalDepth   bool
	ReuseMargin    int
	symbolLen      uint16      // Length of active part of the symbol table.
	maxCount       int         // count of the most probable symbol
	clearCount     bool        // clear count
	actualTableLog uint8       // Selected tablelog.
	prevTableLog   uint8       // Tablelog for previous table
	prevTable      huff0cTable // Table used for previous compression.
	cTable         huff0cTable // compression table
	oldTable       huff0cTable // prevTable before the last new table, for RestorePrevTable.
	oldTableLog    uint8
	canRestore     bool // oldTable can be restored.
}

const (
	literalsBlockRaw literalsBlockType = iota
	literalsBlockRLE
	literalsBlockCompressed
	literalsBlockTreeless
)

// dropUnwrittenTable stops later blocks reusing the literal table after
// compressed literals are written raw: a new table became the previous one,
// but the decoder never gets it. With highRatio, the table the decoder has
// is restored instead.
//
//lean:requires b != nil && litEnc != nil && huffReady(*litEnc)
//lean:ensures b != nil && litEnc != nil && *b == *old(b) && dropped(*old(litEnc), *litEnc, reUsed, b.highRatio)
func (b *blockEnc) dropUnwrittenTable(litEnc *huff0Scratch, reUsed bool) {
	switch {
	case reUsed:
	case b.highRatio:
		litEnc.RestorePrevTable()
	default:
		litEnc.Reuse = huff0ReusePolicyNone
	}
}

// setLitOptions sets up the literal encoder for the block.
//
//lean:requires b != nil && litEnc != nil
//lean:ensures b != nil && litEnc != nil && *b == *old(b) && alike(*old(litEnc), *litEnc)
func (b *blockEnc) setLitOptions(litEnc *huff0Scratch) {
	litEnc.ReuseMargin = 0
	if b.highRatio {
		// The exact size checks keep raw literals when they are smaller.
		litEnc.WantLogLess = 0
		litEnc.OptimalDepth = b.ultra
	}
}

// minHuffLits returns the fewest literals worth Huffman coding.
//
//lean:requires b != nil
//lean:ensures b != nil && *b == *old(b) && 6 <= result && result <= 17
func (b *blockEnc) minHuffLits() int {
	if b.highRatio {
		return 6
	}
	return 17
}

// encodeLiterals is the part of encodeBlock that writes the literals section, as a function of its own. DictLitEnc is the table of the dictionary, if no block has used one yet. It is nil afterwards.
// HuffSection is the size of the section if it is compressed, and else 0. NewTable says that huff0 made a new table, even if the section doesn't use it.
//
//lean:requires b != nil && 0 <= b.dictMargin && b.dictMargin < 1<<16 && len(output) < 1<<36 && len(literals) <= 1<<17
//lean:requires litEnc != nil && huffReady(*litEnc) && (dictLitEnc != nil ==> huffReady(*dictLitEnc))
//lean:ensures err == nil && b != nil && b.highRatio == old(b).highRatio && b.ultra == old(b).ultra && b.dictMargin == old(b).dictMargin && b.seqMargin < 1<<19
//lean:ensures litEnc != nil && huffReady(*litEnc) && (dictLitEnc != nil ==> huffEqual(*old(dictLitEnc), *dictLitEnc)) && eq(old(literals), literals)
//lean:ensures len(result) <= len(old(output))+len(literals)+3 && 0 <= huffSection && (huffSection > 0 ==> len(literals) > 0 && huffSection == len(result)-len(old(output)))
//lean:ensures littered(*old(litEnc), old(dictLitEnc), *litEnc, old(literals), old(output), result)
//lean:ensures undone(*old(litEnc), old(dictLitEnc), *litEnc, newTable)
func (b *blockEnc) encodeLiterals(output, literals []byte, raw bool, litEnc, dictLitEnc *huff0Scratch) (result []byte, huffSection int, newTable bool, err error) {
	result = slices.Clone(output)
	var lh literalsHeader
	var (
		out            []byte
		reUsed, single bool
	)
	b.setLitOptions(litEnc)
	b.seqMargin = 0
	if dictLitEnc != nil {
		litEnc.TransferCTable(dictLitEnc)
		litEnc.Reuse = huff0ReusePolicyAllow
		litEnc.ReuseMargin = b.dictMargin
		b.seqMargin = uint32(b.dictMargin) * 8
	}
	if len(literals) >= 1024 && !raw {
		// Use 4 Streams.
		packed, again, failed := huff0Compress4X(literals, litEnc)
		out, reUsed, err = slices.Clone(packed), again, failed
	} else if len(literals) >= b.minHuffLits() && !raw {
		// Use 1 stream
		single = true
		packed, again, failed := huff0Compress1X(literals, litEnc)
		out, reUsed, err = slices.Clone(packed), again, failed
	} else {
		err = huff0ErrIncompressible
	}
	newTable = err == nil && !reUsed

	if err == nil && len(out)+5 > len(literals) {
		// If we are close, we may still be worse or equal to raw.
		var lh literalsHeader
		lh.setSize(len(literals))
		szRaw := lh.size()
		lh.setSizes(len(out), len(literals), single)
		szComp := lh.size()
		if len(out)+szComp >= len(literals)+szRaw {
			err = huff0ErrIncompressible
			b.dropUnwrittenTable(litEnc, reUsed)
		}
	}
	switch {
	case err == huff0ErrIncompressible:
		lh.setType(literalsBlockRaw)
		lh.setSize(len(literals))
		result = lh.appendTo(result)
		result = append(result, literals...)
	case err == huff0ErrUseRLE:
		lh.setType(literalsBlockRLE)
		lh.setSize(len(literals))
		result = lh.appendTo(result)
		result = append(result, literals[0])
	case err == nil:
		// Compressed litLen...
		if reUsed {
			lh.setType(literalsBlockTreeless)
		} else {
			lh.setType(literalsBlockCompressed)
		}
		lh.setSizes(len(out), len(literals), single)
		result = lh.appendTo(result)
		result = append(result, out...)
		litEnc.Reuse = huff0ReusePolicyAllow
	default:
		return result, 0, false, err
	}
	// Size of the literals section if Huffman coded.
	huffSection = 0
	if err == nil {
		huffSection = len(result) - len(output)
	}
	return result, huffSection, newTable, nil
}
