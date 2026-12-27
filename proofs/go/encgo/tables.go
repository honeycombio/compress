// Made by annotate.py from zstd. Do not edit.

package encgo

import "slices"

// encodeTables is the part of encodeBlock that writes what stands in front of the bitstream of the sequences, as a function of its own.
// Cur are the encoders for new tables, Prev those of the block before, and Std those of Predefined_Mode.
//
//lean:requires b != nil && b.seqMargin < 1<<19 && 1 <= len(sequences) && len(sequences) <= 65535 && small(sequences) && len(output) < 1<<37
//lean:requires llCur != nil && llPrev != nil && llStd != nil && blank(*llCur) && standing(0, *llPrev) && standard(0, *llStd)
//lean:requires ofCur != nil && ofPrev != nil && ofStd != nil && blank(*ofCur) && standing(1, *ofPrev) && standard(1, *ofStd)
//lean:requires mlCur != nil && mlPrev != nil && mlStd != nil && blank(*mlCur) && standing(2, *mlPrev) && standard(2, *mlStd)
//lean:ensures err == nil && b != nil && b.highRatio == old(b).highRatio && b.seqMargin == old(b).seqMargin && len(sequences) == len(old(sequences)) && allCoded(old(sequences), sequences) && named(sequences) && len(result) < 1<<38
//lean:ensures llCur != nil && llPrev != nil && llStd != nil && blank(*llCur) && equal(*old(llPrev), *llPrev) && equal(*old(llStd), *llStd) && ll != nil && suits(0, *ll, sequences)
//lean:ensures llM <= 3 && (llM == compModePredefined ==> equal(*ll, *llStd)) && (llM == compModeRLE || llM == compModeFSE ==> equal(*ll, *llCur)) && (llM == compModeRepeat ==> equal(*ll, *llPrev))
//lean:ensures ofCur != nil && ofPrev != nil && ofStd != nil && blank(*ofCur) && equal(*old(ofPrev), *ofPrev) && equal(*old(ofStd), *ofStd) && of != nil && suits(1, *of, sequences)
//lean:ensures ofM <= 3 && (ofM == compModePredefined ==> equal(*of, *ofStd)) && (ofM == compModeRLE || ofM == compModeFSE ==> equal(*of, *ofCur)) && (ofM == compModeRepeat ==> equal(*of, *ofPrev))
//lean:ensures mlCur != nil && mlPrev != nil && mlStd != nil && blank(*mlCur) && equal(*old(mlPrev), *mlPrev) && equal(*old(mlStd), *mlStd) && ml != nil && suits(2, *ml, sequences)
//lean:ensures mlM <= 3 && (mlM == compModePredefined ==> equal(*ml, *mlStd)) && (mlM == compModeRLE || mlM == compModeFSE ==> equal(*ml, *mlCur)) && (mlM == compModeRepeat ==> equal(*ml, *mlPrev))
//lean:ensures fronted(old(output), result, sequences, *llPrev, *ofPrev, *mlPrev, *ll, *of, *ml)
func (b *blockEnc) encodeTables(output []byte, sequences []seq, llCur, ofCur, mlCur, llPrev, ofPrev, mlPrev, llStd, ofStd, mlStd *fseEncoder) (result []byte, ll, of, ml *fseEncoder, llM, ofM, mlM seqCompMode, err error) {
	out := slices.Clone(output)
	// Write the number of sequences
	switch {
	case len(sequences) < 128:
		out = append(out, uint8(len(sequences)))
	case len(sequences) < 0x7f00: // n>>8 <= 126, so the high byte stays < 255.
		n := len(sequences)
		out = append(out, 128+uint8(n>>8), uint8(n))
	default:
		// Blocks are at most maxCompressedBlockSize, so n-0x7f00 stays
		// below 65536 and fits the 16-bit remainder.
		n := len(sequences) - 0x7f00
		out = append(out, 255, uint8(n), uint8(n>>8))
	}
	b.genCodes(sequences, llCur, ofCur, mlCur)
	// The format allows offset tables up to log 8, the others up to 9.
	llEnc, llMode, _, err := b.chooseComp(len(sequences), nil, llCur, llPrev, llStd, sequences[0].llCode, 9)
	if err != nil {
		return out, nil, nil, nil, 0, 0, 0, err
	}
	ofEnc, ofMode, _, err := b.chooseComp(len(sequences), nil, ofCur, ofPrev, ofStd, sequences[0].ofCode, 8)
	if err != nil {
		return out, nil, nil, nil, 0, 0, 0, err
	}
	mlEnc, mlMode, _, err := b.chooseComp(len(sequences), nil, mlCur, mlPrev, mlStd, sequences[0].mlCode, 9)
	if err != nil {
		return out, nil, nil, nil, 0, 0, 0, err
	}

	// Write compression mode
	mode := uint8(llMode)<<6 | uint8(ofMode)<<4 | uint8(mlMode)<<2
	out = append(out, mode)
	out, err = llEnc.writeCount(out)
	if err != nil {
		return out, nil, nil, nil, 0, 0, 0, err
	}
	out, err = ofEnc.writeCount(out)
	if err != nil {
		return out, nil, nil, nil, 0, 0, 0, err
	}
	out, err = mlEnc.writeCount(out)
	if err != nil {
		return out, nil, nil, nil, 0, 0, 0, err
	}
	return out, llEnc, ofEnc, mlEnc, llMode, ofMode, mlMode, nil
}
