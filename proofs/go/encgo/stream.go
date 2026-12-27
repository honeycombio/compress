// Made by annotate.py from zstd. Do not edit.

package encgo

import "slices"

const (
	maxLLCode = 35
	maxMLCode = 52
)

var llBitsTable = [maxLLCode + 1]byte{
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	1, 1, 1, 1, 2, 2, 3, 3,
	4, 6, 7, 8, 9, 10, 11, 12,
	13, 14, 15, 16}

var mlBitsTable = [maxMLCode + 1]byte{
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	1, 1, 1, 1, 2, 2, 3, 3,
	4, 4, 5, 7, 8, 9, 10, 11,
	12, 13, 14, 15, 16}

// encodeStream is the part of encodeBlock that writes the bitstream of the sequences, as a function of its own.
//
//lean:requires 1 <= len(sequences) && len(sequences) <= 65535 && named(sequences) && len(output) < 1<<38
//lean:requires llEnc != nil && ofEnc != nil && mlEnc != nil && suits(0, *llEnc, sequences) && suits(1, *ofEnc, sequences) && suits(2, *mlEnc, sequences)
//lean:ensures llEnc != nil && ofEnc != nil && mlEnc != nil && extended(0, *old(llEnc), *llEnc) && extended(1, *old(ofEnc), *ofEnc) && extended(2, *old(mlEnc), *mlEnc)
//lean:ensures said(old(output), result, old(sequences), *old(llEnc), *old(ofEnc), *old(mlEnc))
func encodeStream(output []byte, sequences []seq, llEnc, ofEnc, mlEnc *fseEncoder) []byte {
	wr := new(bitWriter)
	wr.reset(output)

	ll, of, ml := new(cState), new(cState), new(cState)

	// Current sequence
	seq := len(sequences) - 1
	s := sequences[seq]
	llEnc.setBits(slices.Clone(llBitsTable[:]))
	mlEnc.setBits(slices.Clone(mlBitsTable[:]))
	ofEnc.setBits(nil)

	llTT, ofTT, mlTT := slices.Clone(llEnc.ct.symbolTT[:256]), slices.Clone(ofEnc.ct.symbolTT[:256]), slices.Clone(mlEnc.ct.symbolTT[:256])

	// We have 3 bounds checks here (and in the loop).
	// Since we are iterating backwards it is kinda hard to avoid.
	llB, ofB, mlB := llTT[s.llCode], ofTT[s.ofCode], mlTT[s.mlCode]
	ll.init(&llEnc.ct, llB)
	of.init(&ofEnc.ct, ofB)
	wr.flush32()
	ml.init(&mlEnc.ct, mlB)

	// Each of these lookups also generates a bounds check.
	wr.addBits32NC(s.litLen, llB.outBits)
	wr.addBits32NC(s.matchLen, mlB.outBits)
	wr.flush32()
	wr.addBits32NC(s.offset, ofB.outBits)
	seq--
	wr.flush32()

	// Store sequences in reverse, with the bit writer and states in locals.
	// flush stores 8 bytes and advances by whole bytes, so each chunk
	// checks room for seqMaxBytes per sequence plus the store's slack.
	w := bitState{c: wr.bitContainer, nb: uint(wr.nBits), pos: len(wr.out)}
	buf := full(wr.out)
	ofState, mlState, llState := of.state, ml.state, ll.state
	ofTab, mlTab, llTab := slices.Clone(ofEnc.ct.stateTable), slices.Clone(mlEnc.ct.stateTable), slices.Clone(llEnc.ct.stateTable)
	buf, w, ofState, mlState, llState = encodeSeqs(sequences, seq, buf, w, ofTT, mlTT, llTT, ofTab, mlTab, llTab, ofState, mlState, llState)
	wr.bitContainer, wr.nBits, wr.out = w.c, uint8(w.nb), buf[:w.pos]
	of.state, ml.state, ll.state = ofState, mlState, llState
	ml.flush(wr, mlEnc.actualTableLog)
	of.flush(wr, ofEnc.actualTableLog)
	ll.flush(wr, llEnc.actualTableLog)
	wr.close()
	return wr.out
}
