// Made by annotate.py from zstd. Do not edit.

package encgo

import (
	"math"
	"math/bits"
)

const (
	maxLiteralLengthSymbol = 35
	maxOffsetBits          = 30
	maxMatchLengthSymbol   = 52
)

var llCodeTable = [64]byte{0, 1, 2, 3, 4, 5, 6, 7,
	8, 9, 10, 11, 12, 13, 14, 15,
	16, 16, 17, 17, 18, 18, 19, 19,
	20, 20, 20, 20, 21, 21, 21, 21,
	22, 22, 22, 22, 22, 22, 22, 22,
	23, 23, 23, 23, 23, 23, 23, 23,
	24, 24, 24, 24, 24, 24, 24, 24,
	24, 24, 24, 24, 24, 24, 24, 24}

var mlCodeTable = [128]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
	16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31,
	32, 32, 33, 33, 34, 34, 35, 35, 36, 36, 36, 36, 37, 37, 37, 37,
	38, 38, 38, 38, 38, 38, 38, 38, 39, 39, 39, 39, 39, 39, 39, 39,
	40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40,
	41, 41, 41, 41, 41, 41, 41, 41, 41, 41, 41, 41, 41, 41, 41, 41,
	42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42,
	42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42, 42}

// llCode returns the code that represents the literal length requested.
//
//lean:requires litLength < 1<<17
//lean:ensures result <= 35 && namesLL(result, litLength)
func llCode(litLength uint32) uint8 {
	const llDeltaCode = 19
	if litLength <= 63 {
		return llCodeTable[litLength&63]
	}
	return uint8(highBit(litLength)) + llDeltaCode
}

// note : mlBase = matchLength - MINMATCH;
// because it's the format it's stored in seqStore->sequences
//
//lean:requires mlBase < 1<<17
//lean:ensures result <= 52 && namesML(result, mlBase)
func mlCode(mlBase uint32) uint8 {
	const mlDeltaCode = 36
	if mlBase <= 127 {
		return mlCodeTable[mlBase&127]
	}
	return uint8(highBit(mlBase)) + mlDeltaCode
}

//lean:requires offset != 0 && offset < 1<<31
//lean:ensures result <= 30 && namesOF(result, offset)
func ofCode(offset uint32) uint8 {
	// A valid offset will always be > 0.
	return uint8(bits.Len32(offset) - 1)
}

// histMax returns the highest non-zero symbol index and the largest count in h.
//
//lean:requires 1 <= len(h) && len(h) <= 256
//lean:ensures int(maxSym) < len(h) && topmost(h, maxSym, maxCount)
func histMax(h []uint32) (maxSym uint8, maxCount int) {
	var ms int
	var mc uint32
	//lean:invariant 0 <= ms && ms < len(h) && seen(h, i, ms, mc)
	for i, v := range h {
		if v != 0 {
			ms = i
		}
		mc = max(mc, v)
	}
	return uint8(ms), int(mc)
}

// HistogramFinished can be called to indicate that the histogram has been populated.
// maxSymbol is the index of the highest set symbol of the next data segment.
// maxCount is the number of entries in the most populated entry.
// These are accepted at face value.
//
//lean:requires s != nil
//lean:ensures s != nil && finished(*old(s), *s, maxSymbol, maxCount)
func (s *fseEncoder) HistogramFinished(maxSymbol uint8, maxCount int) {
	s.maxCount = maxCount
	s.symbolLen = uint16(maxSymbol) + 1
	s.clearCount = maxCount != 0
}

//lean:requires b != nil && 1 <= len(sequences) && len(sequences) <= 65535 && small(sequences)
//lean:requires llEnc != nil && ofEnc != nil && mlEnc != nil && fresh(*llEnc) && fresh(*ofEnc) && fresh(*mlEnc)
//lean:ensures len(sequences) == len(old(sequences)) && allCoded(old(sequences), sequences) && llEnc != nil && ofEnc != nil && mlEnc != nil && b != nil && b.highRatio == old(b).highRatio && b.seqMargin == old(b).seqMargin
//lean:ensures recounted(*old(llEnc), *llEnc) && histogramLL(*llEnc, sequences)
//lean:ensures recounted(*old(ofEnc), *ofEnc) && histogramOF(*ofEnc, sequences)
//lean:ensures recounted(*old(mlEnc), *mlEnc) && histogramML(*mlEnc, sequences)
func (b *blockEnc) genCodes(sequences []seq, llEnc, ofEnc, mlEnc *fseEncoder) {
	if len(sequences) == 0 {
		// nothing to do
		return
	}
	if len(sequences) > math.MaxUint16 {
		panic("can only encode up to 64K sequences")
	}
	// No bounds checks after here:
	//lean:invariant llEnc != nil && cleared(*old(llEnc), *llEnc, i)
	for i := range maxLiteralLengthSymbol + 1 {
		llEnc.count[i] = 0
	}
	//lean:invariant ofEnc != nil && cleared(*old(ofEnc), *ofEnc, i)
	for i := range maxOffsetBits + 1 {
		ofEnc.count[i] = 0
	}
	//lean:invariant mlEnc != nil && cleared(*old(mlEnc), *mlEnc, i)
	for i := range maxMatchLengthSymbol + 1 {
		mlEnc.count[i] = 0
	}

	//lean:invariant len(sequences) == len(old(sequences)) && llEnc != nil && ofEnc != nil && mlEnc != nil && coded(old(sequences), sequences, i)
	//lean:invariant talliedLL(*old(llEnc), *llEnc, sequences, i) && talliedOF(*old(ofEnc), *ofEnc, sequences, i) && talliedML(*old(mlEnc), *mlEnc, sequences, i)
	for i := range sequences {
		seq := &sequences[i]
		v := llCode(seq.litLen)
		seq.llCode = v
		llEnc.count[v]++

		v = ofCode(seq.offset)
		seq.ofCode = v
		ofEnc.count[v]++

		v = mlCode(seq.matchLen)
		seq.mlCode = v
		mlEnc.count[v]++
	}

	mlSym, mlMax := histMax(headCount(mlEnc.count, maxMatchLengthSymbol+1))
	mlEnc.HistogramFinished(mlSym, mlMax)
	ofSym, ofMax := histMax(headCount(ofEnc.count, maxOffsetBits+1))
	ofEnc.HistogramFinished(ofSym, ofMax)
	llSym, llMax := histMax(headCount(llEnc.count, maxLiteralLengthSymbol+1))
	llEnc.HistogramFinished(llSym, llMax)
}
