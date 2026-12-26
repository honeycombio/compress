// What only the proofs need: nobody has to trust a word of it.
//
//lean:import Bridge.EncFacts
//lean:import Bridge.CodeFacts
package encgo

// left is what gets smaller in the loop: a round without room for a sequence makes room for all of them.
//
//lean:def 2 * (seq.toInt + 1) + if buf.data.size < w.pos.toInt + 28 then 1 else 0
func left(seq int, buf []byte, w bitState) int { return 0 }

// start says that b begins with a.
//
//lean:def b.data.toList.take a.data.size = a.data.toList
func start(a, b []byte) bool { return true }

// encodeSeqsChunk stands for zstd's, which calls the assembly. Bridge/Contracts.lean proves the contract.
//
//lean:trusted
//lean:requires 0 <= stop+1 && stop < seqIdx && seqIdx < len(seqs) && len(seqs) < 1<<40
//lean:requires 0 <= w.pos && w.pos+12*(seqIdx-stop)+16 <= len(buf) && len(buf) < 1<<46 && w.nb <= 37 && few(w)
//lean:requires len(ofTT) == 256 && len(mlTT) == 256 && len(llTT) == 256 && len(ofTab) <= 512 && len(mlTab) <= 512 && len(llTab) <= 512
//lean:requires fits(seqs, stop, seqIdx, ofTT, mlTT, llTT, ofTab, mlTab, llTab, ofState, mlState, llState)
//lean:ensures len(buf) == len(old(buf)) && 0 <= w2.pos
//lean:ensures wrote(seqs, stop, seqIdx, ofTT, mlTT, llTT, ofTab, mlTab, llTab, ofState, mlState, llState, old(buf), w, ofState2, mlState2, llState2, buf, w2)
func encodeSeqsChunk(seqs []seq, seqIdx, stop int, buf []byte, w bitState, ofTT, mlTT, llTT []symbolTransform, ofTab, mlTab, llTab []uint16, ofState, mlState, llState uint16) (w2 bitState, ofState2, mlState2, llState2 uint16) {
	buf[0] = 0
	return
}

// sums says that cumul has the first cell of each symbol up to number i.
//
//lean:def 256 ≤ cumul.data.size ∧ ∀ j, j ≤ i.toInt.toNat → (cumul.data[j]!).toInt = Zstd.Fse.first ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) j
func sums(d fseEncoder, cumul [256]int16, i int) bool { return true }

// lows says that those of the first i symbols that have a probability below 1 are in the table.
//
//lean:def Zstd.Fse.Lows d.actualTableLog.toNat ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) i.toInt.toNat (d.ct.tableSymbol.data.toList.map (·.toNat)) high.toNat
func lows(d fseEncoder, i int, high uint32) bool { return true }

// going says that the symbols before number i are in the table, and r of the cells of symbol i. The next place is position.
//
//lean:def ∃ q, Zstd.Fse.Going d.actualTableLog.toNat ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) ((Zstd.Fse.othersTo ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) i.toInt.toNat).length + r.toInt.toNat) q (d.ct.tableSymbol.data.toList.map (·.toNat)) high.toNat position.toNat
func going(d fseEncoder, i int, r int16, high, position uint32) bool { return true }

// gone is going with one more cell of symbol i.
//
//lean:def ∃ q, Zstd.Fse.Going d.actualTableLog.toNat ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) ((Zstd.Fse.othersTo ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) i.toInt.toNat).length + r.toInt.toNat + 1) q (d.ct.tableSymbol.data.toList.map (·.toNat)) high.toNat position.toNat
func gone(d fseEncoder, i int, r int16, high, position uint32) bool { return true }

// free says that the place is free, or that all cells are done and it is 0.
//
//lean:def Zstd.Fse.Free ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) ((Zstd.Fse.othersTo ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) i.toInt.toNat).length + r.toInt.toNat) position.toNat
func free(d fseEncoder, i int, r int16, position uint32) bool { return true }

// rest is how many places are left until the first one comes again.
//
//lean:def Zstd.Fse.rest (2 ^ d.actualTableLog.toNat) position.toNat
func rest(d fseEncoder, position uint32) int { return 0 }

// spread says that the table has the symbol of each cell.
//
//lean:def ∀ u, u < 2 ^ d.actualTableLog.toNat → (d.ct.tableSymbol.data.toList.map (·.toNat)).getD u 0 = Zstd.Fse.symbol (2 ^ d.actualTableLog.toNat) ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) u
func spread(d fseEncoder) bool { return true }

// placed says that the first u cells are in the state table, sorted by symbol.
//
//lean:def 256 ≤ cumul.data.size ∧ Zstd.Enc.Placed d.actualTableLog.toNat ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) u.toInt.toNat (cumul.data.toList.map (·.toInt)) (d.ct.stateTable.data.toList.map (·.toNat))
func placed(d fseEncoder, cumul [256]int16, u int) bool { return true }

// filed says it of all cells.
//
//lean:def ∀ w, w < 2 ^ d.actualTableLog.toNat → (d.ct.stateTable.data.toList.map (·.toNat)).getD (Zstd.Fse.first ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) (Zstd.Fse.symbol (2 ^ d.actualTableLog.toNat) ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) w) + Zstd.Fse.before d.actualTableLog.toNat ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) w (Zstd.Fse.symbol (2 ^ d.actualTableLog.toNat) ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) w)) 0 = 2 ^ d.actualTableLog.toNat + w
func filed(d fseEncoder) bool { return true }

// entries says that the first i symbols have their entries in symbolTT.
//
//lean:def total.toInt = Zstd.Fse.first ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) i.toInt.toNat ∧ Zstd.Enc.Entries d.actualTableLog.toNat ((d.norm.data.toList.map (·.toInt)).take d.symbolLen.toNat) i.toInt.toNat (d.ct.symbolTT.data.toList.map (·.deltaNbBits.toNat)) (d.ct.symbolTT.data.toList.map (·.deltaFindState.toInt))
func entries(d fseEncoder, i int, total int16) bool { return true }

// begins says that norm begins with r.
//
//lean:def ∀ k : Nat, k < r.data.size → r.data[k]! = norm.data[k]!
func begins(norm [256]int16, r []int16) bool { return true }

// logOf says that n is the number of the highest bit of v.
//
//lean:def n.toNat = Nat.log2 v.toNat
func logOf(v, n uint32) bool { return true }

// steps says that r is how far the next place is, in a table with t cells.
//
//lean:def r.toNat = Zstd.Fse.step t.toNat
func steps(t, r uint32) bool { return true }
