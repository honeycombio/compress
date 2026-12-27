// What only the proofs need: nobody has to trust a word of it.
//
//lean:import Bridge.EncFacts
//lean:import Bridge.CodeFacts
//lean:import Bridge.ShareNums
//lean:import Bridge.CountNums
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

// logOf says that n is the number of the highest bit of v, or -1 if v is 0.
//
//lean:def n.toNat = if v = 0 then 4294967295 else Nat.log2 v.toNat
func logOf(v, n uint32) bool { return true }

// steps says that r is how far the next place is, in a table with t cells.
//
//lean:def r.toNat = Zstd.Fse.step t.toNat
func steps(t, r uint32) bool { return true }

// The rest is for normalizeCountMax. The words that Bridge/ShareNums.lean explains are for fse's normalizeCount too.

// relogged says that d and e have the same fields, but for the log.
//
//lean:def e = { d with actualTableLog := e.actualTableLog }
func relogged(d, e fseEncoder) bool { return true }

// renormed says that d and e have the same fields, but for the probabilities, their log, which is log, and useRLE, which is false.
//
//lean:def ∃ ns : Slice Int16, e = { d with norm := ns, actualTableLog := log, useRLE := false } ∧ ns.data.size = d.norm.data.size
func renormed(d, e fseEncoder, log uint8) bool { return true }

// tells says that r has the first n counts.
//
//lean:def Bridge.Sharing.Heads count n r
func tells(count [256]uint32, n uint16, r []uint32) bool { return true }

// tally says that the log is good for these counts.
//
//lean:def Bridge.Sharing.Tally d.count d.symbolLen d.actualTableLog length.toInt.toNat ∧ d.norm.data.size = 256 ∧ 0 ≤ length.toInt
func tally(d fseEncoder, length int) bool { return true }

// uncounted says that d and e have the same fields, but for the probabilities.
//
//lean:def ∃ ns : Slice Int16, e = { d with norm := ns } ∧ ns.data.size = d.norm.data.size
func uncounted(d, e fseEncoder) bool { return true }

// first1 is FirstAt.
//
//lean:def Bridge.Sharing.FirstAt d.count d.actualTableLog d.norm length.toInt.toNat i still largest p
func first1(d fseEncoder, length, i int, still int16, largest int, p int16) bool { return true }

// rare is RareAt.
//
//lean:def Bridge.Sharing.RareAt d.count d.actualTableLog d.norm length.toInt.toNat i dist total one
func rare(d fseEncoder, length, i int, dist, total, one uint32) bool { return true }

// second is SecondAt.
//
//lean:def Bridge.Sharing.SecondAt d.count d.symbolLen d.actualTableLog d.norm length.toInt.toNat i dist total one
func second(d fseEncoder, length, i int, dist, total, one uint32) bool { return true }

// rest1 is RestAt.
//
//lean:def Bridge.Sharing.RestAt d.count d.symbolLen d.actualTableLog d.norm i dist total mid step t
func rest1(d fseEncoder, i int, dist, total uint32, mid, step, t uint64) bool { return true }

// rounds is RoundAt.
//
//lean:def Bridge.Sharing.RoundAt d.count d.symbolLen d.actualTableLog d.norm i left
func rounds(d fseEncoder, i, left uint32) bool { return true }

// turns is what gets smaller then.
//
//lean:def Bridge.Sharing.turns d.symbolLen d.norm i left
func turns(d fseEncoder, i, left uint32) int { return 0 }

// The rest is for writeCount: the words that Bridge/CountNums.lean explains.

// counting is At.
//
//lean:def Bridge.Writing.At d.norm d.symbolLen d.actualTableLog old i most prev false c n out o
func counting(d fseEncoder, old []byte, i uint16, most int16, prev bool, c uint32, n uint, out []byte, o int) bool {
	return true
}

// power is Power.
//
//lean:def Bridge.Writing.Power t n
func power(t int16, n uint) bool { return true }

// zeros is Zeros.
//
//lean:def Bridge.Writing.Zeros d.norm d.symbolLen i j
func zeros(d fseEncoder, i, j uint16) bool { return true }

// owed is Waits.
//
//lean:def Bridge.Writing.Waits i j n
func owed(i, j uint16, n uint) bool { return true }

// The rest is for chooseComp.

// covers says that d is a table with a probability for each code that hist counts.
//
//lean:def d.useRLE = false ∧ hist.data.size ≤ d.symbolLen.toNat ∧ ∀ k : Nat, k < hist.data.size → hist.data[k]! ≠ 0 → d.norm.data[k]! ≠ 0
func covers(d fseEncoder, hist []uint32) bool { return true }

// covers0 says it of the first n of them.
//
//lean:def ∀ k : Nat, k < n.toInt.toNat → hist.data[k]! ≠ 0 → d.norm.data[k]! ≠ 0
func covers0(d fseEncoder, hist []uint32, n int) bool { return true }

// The rest is for genCodes.

// namesLL says that c is the code of the literal length v. The others say it of a match length less 3, and of an offset.
//
//lean:def Zstd.Written.Names .ll c.toNat v.toNat
func namesLL(c uint8, v uint32) bool { return true }

//lean:def Zstd.Written.Names .ml c.toNat (v.toNat + 3)
func namesML(c uint8, v uint32) bool { return true }

//lean:def Zstd.Written.Names .off c.toNat v.toNat
func namesOF(c uint8, v uint32) bool { return true }

// coded says that the first n sequences have their codes, and that nothing else is changed.
//
//lean:def new.data.size = old.data.size ∧ (∀ k : Nat, k < old.data.size → new.data[k]! = { old.data[k]! with llCode := (new.data[k]!).llCode, mlCode := (new.data[k]!).mlCode, ofCode := (new.data[k]!).ofCode }) ∧ Zstd.Written.Named n.toInt.toNat (fun k => (old.data[k]!).litLen.toNat) (fun k => (old.data[k]!).matchLen.toNat + 3) (fun k => (old.data[k]!).offset.toNat) (fun k => (new.data[k]!).llCode.toNat) (fun k => (new.data[k]!).mlCode.toNat) (fun k => (new.data[k]!).ofCode.toNat)
func coded(old, new []seq, n int) bool { return true }

// talliedLL says that the first 36 counts of e are how often the first n sequences have each code for a literal length, and that the rest of e is as in d.
//
//lean:def e = { d with count := e.count } ∧ Zstd.Written.Tallied (fun k => (seqs.data[k]!).llCode.toNat) 36 n.toInt.toNat e.count
func talliedLL(d, e fseEncoder, seqs []seq, n int) bool { return true }

//lean:def e = { d with count := e.count } ∧ Zstd.Written.Tallied (fun k => (seqs.data[k]!).ofCode.toNat) 31 n.toInt.toNat e.count
func talliedOF(d, e fseEncoder, seqs []seq, n int) bool { return true }

//lean:def e = { d with count := e.count } ∧ Zstd.Written.Tallied (fun k => (seqs.data[k]!).mlCode.toNat) 53 n.toInt.toNat e.count
func talliedML(d, e fseEncoder, seqs []seq, n int) bool { return true }

// cleared says that the first n counts are 0, and that the rest of e is as in d.
//
//lean:def e = { d with count := e.count } ∧ e.count.data.size = 256 ∧ ∀ c : Nat, c < n.toInt.toNat → e.count.data[c]! = 0
func cleared(d, e fseEncoder, n int) bool { return true }

// seen says what histMax knows of the first n counts: the last one that is not 0, and the largest.
//
//lean:def (∀ k : Nat, k < n.toInt.toNat → (h.data[k]!).toNat ≤ mc.toNat ∧ (ms.toInt.toNat < k → h.data[k]! = 0)) ∧ (mc = 0 ∨ h.data[ms.toInt.toNat]! ≠ 0 ∧ ∃ k : Nat, k < n.toInt.toNat ∧ h.data[k]! = mc)
func seen(h []uint32, n, ms int, mc uint32) bool { return true }

// topmost says what it gives back.
//
//lean:def maxCount.toInt.toNat < 2 ^ 32 ∧ 0 ≤ maxCount.toInt ∧ (∀ k : Nat, k < h.data.size → (h.data[k]!).toNat ≤ maxCount.toInt.toNat ∧ (maxSym.toNat < k → h.data[k]! = 0)) ∧ (maxCount = 0 ∨ h.data[maxSym.toNat]! ≠ 0 ∧ ∃ k : Nat, k < h.data.size ∧ (h.data[k]!).toNat = maxCount.toInt.toNat)
func topmost(h []uint32, maxSym uint8, maxCount int) bool { return true }

// finished says that e is d with the length and the largest count filled in.
//
//lean:def e = { d with symbolLen := e.symbolLen, maxCount := maxCount, clearCount := e.clearCount } ∧ e.symbolLen.toNat = maxSym.toNat + 1
func finished(d, e fseEncoder, maxSym uint8, maxCount int) bool { return true }
