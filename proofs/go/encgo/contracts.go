// Package encgo is the loop of zstd's encode that writes the sequences, with the contract of the assembly that it calls, and buildCTable, which makes its tables.
//
//lean:import TCB.Enc
//lean:import TCB.Code
package encgo

import "slices"

// few says that no bits are waiting but those that w counts.
//
//lean:def w.c.toNat < 2 ^ w.nb.toNat
func few(w bitState) bool { return true }

// fits says that the tables are good for the sequences behind number stop up to number last, from these states.
//
//lean:def (⟨fun | .off => ofTT.data.toList.map (·.deltaNbBits.toNat) | .ml => mlTT.data.toList.map (·.deltaNbBits.toNat) | .ll => llTT.data.toList.map (·.deltaNbBits.toNat), fun | .off => ofTT.data.toList.map (·.deltaFindState.toInt) | .ml => mlTT.data.toList.map (·.deltaFindState.toInt) | .ll => llTT.data.toList.map (·.deltaFindState.toInt), fun | .off => ofTT.data.toList.map (·.outBits.toNat) | .ml => mlTT.data.toList.map (·.outBits.toNat) | .ll => llTT.data.toList.map (·.outBits.toNat), fun | .off => ofTab.data.toList.map (·.toNat) | .ml => mlTab.data.toList.map (·.toNat) | .ll => llTab.data.toList.map (·.toNat), fun | .off => seqs.data.toList.map (·.offset.toNat) | .ml => seqs.data.toList.map (·.matchLen.toNat) | .ll => seqs.data.toList.map (·.litLen.toNat), fun | .off => seqs.data.toList.map (·.ofCode.toNat) | .ml => seqs.data.toList.map (·.mlCode.toNat) | .ll => seqs.data.toList.map (·.llCode.toNat)⟩ : Zstd.Enc.In).Fits (stop.toInt + 1).toNat (last.toInt - stop.toInt).toNat (fun | .off => ofState.toNat | .ml => mlState.toNat | .ll => llState.toNat)
func fits(seqs []seq, stop, last int, ofTT, mlTT, llTT []symbolTransform, ofTab, mlTab, llTab []uint16, ofState, mlState, llState uint16) bool {
	return true
}

// wrote says that these sequences are written, from the output out, the bits of w and these states, and that out2, w2 and the other states are what that leaves.
//
//lean:def (⟨fun | .off => ofTT.data.toList.map (·.deltaNbBits.toNat) | .ml => mlTT.data.toList.map (·.deltaNbBits.toNat) | .ll => llTT.data.toList.map (·.deltaNbBits.toNat), fun | .off => ofTT.data.toList.map (·.deltaFindState.toInt) | .ml => mlTT.data.toList.map (·.deltaFindState.toInt) | .ll => llTT.data.toList.map (·.deltaFindState.toInt), fun | .off => ofTT.data.toList.map (·.outBits.toNat) | .ml => mlTT.data.toList.map (·.outBits.toNat) | .ll => llTT.data.toList.map (·.outBits.toNat), fun | .off => ofTab.data.toList.map (·.toNat) | .ml => mlTab.data.toList.map (·.toNat) | .ll => llTab.data.toList.map (·.toNat), fun | .off => seqs.data.toList.map (·.offset.toNat) | .ml => seqs.data.toList.map (·.matchLen.toNat) | .ll => seqs.data.toList.map (·.litLen.toNat), fun | .off => seqs.data.toList.map (·.ofCode.toNat) | .ml => seqs.data.toList.map (·.mlCode.toNat) | .ll => seqs.data.toList.map (·.llCode.toNat)⟩ : Zstd.Enc.In).Wrote (stop.toInt + 1).toNat (last.toInt - stop.toInt).toNat (fun | .off => ofState.toNat | .ml => mlState.toNat | .ll => llState.toNat) (out.data.toList.map (·.toNat)) ⟨w.c.toNat, w.nb.toNat, w.pos.toInt.toNat⟩ (fun | .off => ofState2.toNat | .ml => mlState2.toNat | .ll => llState2.toNat) (out2.data.toList.map (·.toNat)) ⟨w2.c.toNat, w2.nb.toNat, w2.pos.toInt.toNat⟩
func wrote(seqs []seq, stop, last int, ofTT, mlTT, llTT []symbolTransform, ofTab, mlTab, llTab []uint16, ofState, mlState, llState uint16, out []byte, w bitState, ofState2, mlState2, llState2 uint16, out2 []byte, w2 bitState) bool {
	return true
}

// valid says that d has probabilities as readNCount checks them: Zstd.Fse.Valid of the assembly proofs. There are at most 255 symbols.
//
//lean:def d.norm.data.size = 256 ∧ d.symbolLen.toNat ≤ 255 ∧ Zstd.Fse.Valid d.actualTableLog.toNat ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat)
func valid(d fseEncoder) bool { return true }

// same says that e has the probabilities of d.
//
//lean:def e.symbolLen = d.symbolLen ∧ e.actualTableLog = d.actualTableLog ∧ e.norm = d.norm
func same(d, e fseEncoder) bool { return true }

// sized says that the tables are as long as they must be.
//
//lean:def d.ct.tableSymbol.data.size = 2 ^ d.actualTableLog.toNat ∧ d.ct.stateTable.data.size = 2 ^ d.actualTableLog.toNat ∧ d.ct.symbolTT.data.size = 256
func sized(d fseEncoder) bool { return true }

// encodes says that the tables encode for the decoding table of RFC 8878, 4.1.1, for the probabilities in d.
//
//lean:def (⟨fun c => (d.ct.symbolTT.data.toList.map (·.deltaNbBits.toNat)).getD c 0, fun c => (d.ct.symbolTT.data.toList.map (·.deltaFindState.toInt)).getD c 0, fun c => (d.ct.symbolTT.data.toList.map (·.outBits.toNat)).getD c 0, fun i => (d.ct.stateTable.data.toList.map (·.toNat)).getD i 0⟩ : Zstd.Enc.Table).For d.actualTableLog.toNat ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat)
func encodes(d fseEncoder) bool { return true }

// What follows stands in for code of the package: a cut in annotate.py puts it there. It must do what that code does.

// grow is slices.Grow, and then the slice up to its capacity, which is the least that Go guarantees.
//
//lean:requires 0 <= n && len(b)+n < 1<<62
//lean:ensures len(result) == len(b)+n && start(b, result)
func grow(b []byte, n int) []byte {
	r := make([]byte, len(b)+n)
	copy(r, b)
	return r
}

// head is norm[:n].
//
//lean:requires len(norm) == 256 && n <= 256
//lean:ensures len(result) == int(n) && begins(norm, result)
func head(norm [256]int16, n uint16) []int16 { return slices.Clone(norm[:n]) }
