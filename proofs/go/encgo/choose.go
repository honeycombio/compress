// Made by annotate.py from zstd. Do not edit.

package encgo

import (
	"math"
	"math/bits"
	"slices"
)

type blockEnc struct {
	highRatio bool
	seqMargin uint32 // dictMargin in bits for this block, if its tables are the dictionary's.
}

type seqCompMode uint8

const (
	compModePredefined seqCompMode = iota
	compModeRLE
	compModeFSE
	compModeRepeat
)

const (
	maxEncTableLog = 8
)

//lean:requires s != nil && s.actualTableLog <= 9 && len(s.norm) == 256
//lean:ensures s != nil && remade(*old(s), *s) && single(*s, val)
func (s *fseEncoder) setRLE(val byte) {
	s.allocCtable()
	s.actualTableLog = 0
	s.ct.stateTable = s.ct.stateTable[:1]
	s.ct.symbolTT[val] = symbolTransform{
		deltaFindState: 0,
		deltaNbBits:    0,
	}
	s.rleVal = val
	s.useRLE = true
}

// Approximate symbol cost, as fractional value, using fixed-point format (accuracyLog fractional bits)
// note 1 : assume symbolValue is valid (<= maxSymbolValue)
// note 2 : if freq[symbolValue]==0, @return a fake cost of tableLog+1 bits *
//
//lean:requires s != nil && len(s.ct.symbolTT) == 256
//lean:ensures true
func (s *fseEncoder) bitCost(symbolValue uint8, accuracyLog uint32) uint32 {
	minNbBits := s.ct.symbolTT[symbolValue].deltaNbBits >> 16
	threshold := (minNbBits + 1) << 16
	tableSize := uint32(1) << s.actualTableLog
	deltaFromThreshold := threshold - (s.ct.symbolTT[symbolValue].deltaNbBits + tableSize)
	// linear interpolation (very approximate)
	normalizedDeltaFromThreshold := (deltaFromThreshold << accuracyLog) >> s.actualTableLog
	bitMultiplier := uint32(1) << accuracyLog
	return (minNbBits+1)*bitMultiplier - normalizedDeltaFromThreshold
}

// Returns the cost in bits of encoding the distribution in count using ctable.
// Histogram should only be up to the last non-zero symbol.
// Returns an -1 if ctable cannot represent all the symbols in count.
//
//lean:requires s != nil && usable(*s) && 1 <= len(hist) && len(hist) <= 53
//lean:ensures result == math.MaxUint32 || result < 1<<24 && covers(*s, hist)
func (s *fseEncoder) approxSize(hist []uint32) uint32 {
	if int(s.symbolLen) < len(hist) {
		// More symbols than we have.
		return math.MaxUint32
	}
	if s.useRLE {
		// We will never reuse RLE encoders.
		return math.MaxUint32
	}
	const kAccuracyLog = 8
	badCost := (uint32(s.actualTableLog) + 1) << kAccuracyLog
	var cost uint32
	missing := false
	//lean:invariant missing || covers0(*s, hist, i)
	for i, v := range hist {
		if v == 0 {
			continue
		}
		if s.norm[i] == 0 {
			missing = true
			return math.MaxUint32
		}
		bitCost := s.bitCost(uint8(i), kAccuracyLog)
		if bitCost > badCost {
			return math.MaxUint32
		}
		cost += v * bitCost
	}
	if missing {
		return math.MaxUint32
	}
	return cost >> kAccuracyLog
}

// log2Fix8 returns log2(v) in 8.8 fixed point for v > 0.
// The fraction is interpolated linearly, so it is at most 0.09 low.
//
//lean:requires true
//lean:ensures true
func log2Fix8(v uint32) uint32 {
	k := uint32(bits.Len32(v)) - 1
	return k<<8 | (v<<(31-k))>>23&255
}

// minNewSize returns a lower bound in bits for coding hist, which sums
// to total, with a new table: its entropy, the header and the smallest
// final state flush.
//
//lean:requires len(hist) <= 53
//lean:ensures result < 1<<25
func minNewSize(hist []uint32, total int) uint32 {
	lt := log2Fix8(uint32(total))
	var sum uint32
	// writeCount writes 4 bits of table log, then each count in at least
	// log2(remaining) bits, and every later non-zero count leaves at least
	// one in remaining. A zero count is followed by 2 bits per 3 more zeros, plus 2.
	hdr := uint32(4)
	nnz, zeros := uint32(0), uint32(0)
	//lean:invariant int(nnz)+int(zeros) <= iterations() && iterations() <= len(hist) && int(hdr) <= 4+64*int(nnz)
	for i, c := range slices.Backward(hist) {
		if c == 0 {
			zeros++
			continue
		}
		if zeros > 0 {
			hdr += highBit(nnz+1) + 2 + 2*((zeros-1)/3)
			zeros = 0
		}
		nnz++
		if i > 0 {
			hdr += highBit(nnz + 1)
		}
		sum += c * (lt - log2Fix8(c))
	}
	if zeros > 0 {
		hdr += 2 + 2*((zeros-1)/3)
	}
	// The first count is written with tableLog bits.
	hdr += minEncTablelog
	// log2Fix8 is up to 0.09 bits low, which can raise each cost by as much.
	sum -= min(sum, uint32(total)*24)
	return sum>>8 + (hdr+7)&^7 + minEncTablelog
}

// maxHeaderSize returns the maximum header size in bits.
// This is not exact size, but we want a penalty for new tables anyway.
//
//lean:requires s != nil && s.symbolLen <= 53 && s.actualTableLog <= 9
//lean:ensures result <= 512 && (!s.preDefined ==> 8 <= result)
func (s *fseEncoder) maxHeaderSize() uint32 {
	if s.preDefined {
		return 0
	}
	if s.useRLE {
		return 8
	}
	return (((uint32(s.symbolLen) * uint32(s.actualTableLog)) >> 3) + 3) * 8
}

// chooseComp chooses the cheapest of RLE and the new, predefined and previous table
// for the histogram of nSeq codes in cur, and returns its estimated size in bits.
// rle is the code to use if all sequences have the same one.
// The new table is only built if it could be the cheapest. Its header is written
// to the spare capacity of hdr.
// With b.highRatio, the new table can have table log up to maxLog.
//
//lean:requires b != nil && cur != nil && prev != nil && preDef != nil && b.seqMargin < 1<<19 && len(hdr) == 0 && 8 <= maxLog && maxLog <= 9
//lean:requires histogram(*cur, nSeq) && topped(*cur) && peaked(*cur) && counts(*cur, rle) && !cur.reUsed && !cur.preDefined && cur.actualTableLog <= 9 && usable(*prev) && usable(*preDef)
//lean:ensures result3 == nil && result0 != nil && cur != nil && remade(*old(cur), *cur) && cur.actualTableLog <= 9 && result1 <= 3 && equal(*old(prev), *prev) && equal(*old(preDef), *preDef) && b != nil && b.highRatio == old(b).highRatio && b.seqMargin == old(b).seqMargin
//lean:ensures result1 == compModePredefined ==> equal(*result0, *preDef) && knows(*preDef, *cur)
//lean:ensures result1 == compModeRLE ==> equal(*result0, *cur) && single(*cur, rle) && only(*cur, rle) && cur.maxCount == nSeq
//lean:ensures result1 == compModeFSE ==> equal(*result0, *cur) && !cur.useRLE && cur.maxCount != nSeq && 5 <= cur.actualTableLog && cur.actualTableLog <= maxLog && shared(*cur) && sized(*cur) && encodes(*cur)
//lean:ensures result1 == compModeRepeat ==> equal(*result0, *prev) && knows(*prev, *cur)
func (b *blockEnc) chooseComp(nSeq int, hdr []byte, cur, prev, preDef *fseEncoder, rle, maxLog uint8) (*fseEncoder, seqCompMode, uint32, error) {
	if cur.maxCount == nSeq {
		cur.setRLE(rle)
		return cur, compModeRLE, 8, nil
	}
	cur.useRLE = false
	hist := headCount(cur.count, cur.symbolLen)
	predefSize := preDef.approxSize(hist)
	prevSize := prev.approxSize(hist)
	if predefSize != math.MaxUint32 {
		predefSize += uint32(preDef.actualTableLog)
	}
	if prevSize != math.MaxUint32 {
		prevSize += uint32(prev.actualTableLog)
	}
	if min(predefSize, prevSize) <= minNewSize(hist, nSeq) {
		if predefSize <= prevSize {
			return preDef, compModePredefined, predefSize, nil
		}
		return prev, compModeRepeat, prevSize, nil
	}
	if !b.highRatio {
		maxLog = maxEncTableLog
	}
	if err := cur.normalizeCountMax(nSeq, maxLog); err != nil {
		return nil, 0, 0, err
	}
	nSize := cur.approxSize(hist) + cur.maxHeaderSize()

	// Add a small penalty for new encoders.
	// Don't bother with extremely small (<2 byte gains).
	nSize = nSize + (nSize+2*8*16)>>4
	// The previous table may come from a dictionary and fit poorly,
	// so it is compared against the exact header size, without penalty.
	nSizePrev := nSize
	if prevSize != math.MaxUint32 || b.highRatio {
		if hdr, err := cur.writeCount(hdr); err == nil {
			nSizePrev = cur.approxSize(hist) + uint32(len(hdr))*8
		}
	}
	if b.highRatio {
		// No penalty against the predefined table either.
		nSize = nSizePrev
	}
	// Each stream ends with a flush of tableLog bits.
	nSize += uint32(cur.actualTableLog)
	nSizePrev += uint32(cur.actualTableLog)
	switch {
	case predefSize <= prevSize && predefSize <= nSize:
		return preDef, compModePredefined, predefSize, nil
	case prevSize <= nSizePrev+b.seqMargin:
		// Within the margin, still prefer a smaller predefined table.
		if predefSize <= prevSize {
			return preDef, compModePredefined, predefSize, nil
		}
		return prev, compModeRepeat, prevSize, nil
	default:
		return cur, compModeFSE, nSizePrev, nil
	}
}
