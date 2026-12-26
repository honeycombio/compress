// Package packgo is huff0's compress: it chooses between a new table and the one that the decoder has.
//
//lean:import Bridge.PackLoops
package packgo

import "slices"

// ready says that d may be given to a call.
//
//lean:def (pk% d).Ready
func ready(d Scratch) bool { return true }

// packs says that out is a table and data, or data alone, for the codes that e then keeps.
//
//lean:def Zstd.Written.Packs four (pk% d).log (src.data.toList.map (·.toNat)) (pk% d).held (pk% e).held (.packed (out.data.toList.map (·.toNat)) (e.OutTable.data.toList.map (·.toNat)) (e.OutData.data.toList.map (·.toNat)) reused)
func packs(four bool, d, e Scratch, src, out []byte, reused bool) bool { return true }

// single says that all bytes of src are the same.
//
//lean:def Zstd.Written.Packs four (pk% d).log (src.data.toList.map (·.toNat)) (pk% d).held (pk% e).held .rle
func single(four bool, d, e Scratch, src []byte) bool { return true }

// hard says what is left if src is not written.
//
//lean:def Zstd.Written.Packs four (pk% d).log (src.data.toList.map (·.toNat)) (pk% d).held (pk% e).held .incompressible
func hard(four bool, d, e Scratch, src []byte) bool { return true }

// refuses says that the call is not taken.
//
//lean:def Zstd.Written.Packs four (pk% d).log (src.data.toList.map (·.toNat)) (pk% d).held (pk% e).held .refused
func refuses(four bool, d, e Scratch, src []byte) bool { return true }

// begun says what prepare leaves for src.
//
//lean:def (pk% d).Begun (src.data.toList.map (·.toNat))
func begun(d Scratch, src []byte) bool { return true }

// prepared says that e is d, prepared for src.
//
//lean:def (pk% d).Prepared (pk% e) (src.data.toList.map (·.toNat))
func prepared(d, e Scratch, src []byte) bool { return true }

// clearing says that the first i counts are 0, and that nothing else is changed but TableLog.
//
//lean:def (pk% e) = { (pk% d) with counts := (pk% e).counts, log := (pk% e).log } ∧ (pk% e).counts.length = 256 ∧ 5 ≤ (pk% e).log ∧ (pk% e).log ≤ 11 ∧ ∀ k, k < i.toInt.toNat → (pk% e).counts.getD k 0 = 0
func clearing(d, e Scratch, i int) bool { return true }

// counting says that e has the counts of the first i bytes of src.
//
//lean:def (pk% e) = { (pk% d) with counts := (pk% e).counts } ∧ Zstd.Written.Tally (pk% e).counts ((src.data.toList.map (·.toNat)).take i.toInt.toNat)
func counting(d, e Scratch, src []byte, i int) bool { return true }

// topping says what is known after the first i counts.
//
//lean:def (pk% e) = { (pk% d) with counts := (pk% e).counts, syms := (pk% e).syms } ∧ Zstd.Written.Tally (pk% e).counts (src.data.toList.map (·.toNat)) ∧ Zstd.Written.Topping (pk% e).counts (pk% e).prev.lens (pk% d).syms (pk% e).syms i.toInt.toNat m.toNat use
func topping(d, e Scratch, src []byte, i int, m uint32, use bool) bool { return true }

// counted says what countSimple returns.
//
//lean:def 0 ≤ m.toInt ∧ (pk% d).Counted (pk% e) (src.data.toList.map (·.toNat)) m.toInt.toNat use
func counted(d, e Scratch, src []byte, m int, use bool) bool { return true }

// two says that src has two different bytes, and that its counts are in d.
//
//lean:def (pk% d).Two (src.data.toList.map (·.toNat))
func two(d Scratch, src []byte) bool { return true }

// usable says that prevTable is a code that has every byte of src.
//
//lean:def Zstd.Written.Code (pk% d).prev.lens (pk% d).prev.vals (pk% d).prev.L ∧ (pk% d).prev.L ≤ 11 ∧ Zstd.Written.Known (pk% d).prev.lens (src.data.toList.map (·.toNat))
func usable(d Scratch, src []byte) bool { return true }

// steady says that only cTable and its log are others.
//
//lean:def (pk% e) = { (pk% d) with cur := (pk% e).cur }
func steady(d, e Scratch) bool { return true }

// limited says that e is d with a limit for the codes that is high enough.
//
//lean:def (pk% d).Limited (pk% e)
func limited(d, e Scratch) bool { return true }

// spelled says that n is how many of the first i symbols are used.
//
//lean:def n.toNat = Zstd.Written.usedTo (pk% d).counts i.toInt.toNat
func spelled(d Scratch, i int, n uint32) bool { return true }

// enough says that l bits are enough for the used symbols.
//
//lean:def l.toNat ≤ 30 ∧ Zstd.Written.usedTo (pk% d).counts (pk% d).syms ≤ 2 ^ l.toNat
func enough(d Scratch, l uint8) bool { return true }

// built says that e is d with a new code that has every byte of src.
//
//lean:def (pk% d).Built (pk% e) (src.data.toList.map (·.toNat))
func built(d, e Scratch, src []byte) bool { return true }

// coded says that cTable is a code that has every byte of src.
//
//lean:def Zstd.Written.Code (pk% d).cur.lens (pk% d).cur.vals (pk% d).cur.L ∧ (pk% d).cur.L ≤ 11 ∧ Zstd.Written.Known (pk% d).cur.lens (src.data.toList.map (·.toNat))
func coded(d Scratch, src []byte) bool { return true }

// sized says that cTable has an entry for each symbol up to the last that is used, and no more.
//
//lean:def d.cTable.data.size = d.symbolLen.toNat
func sized(d Scratch) bool { return true }

// wrote says that only Out is another.
//
//lean:def (pk% d).Wrote (pk% e)
func wrote(d, e Scratch) bool { return true }

// headed says that Out is the header for cTable.
//
//lean:def Zstd.Written.Appended [] (pk% d).out (pk% d).cur.lens (pk% d).cur.L
func headed(d Scratch) bool { return true }

// streams says that out is dst and streams for src.
//
//lean:def Zstd.Written.Streams four (dst.data.toList.map (·.toNat)) (out.data.toList.map (·.toNat)) (src.data.toList.map (·.toNat)) (pk% d).cur.lens (pk% d).cur.L
func streams(four bool, d Scratch, dst, src, out []byte) bool { return true }

// laid says that out is streams for src, for the codes of prevTable.
//
//lean:def Zstd.Written.Streams four [] (out.data.toList.map (·.toNat)) (src.data.toList.map (·.toNat)) (pk% d).prev.lens (pk% d).prev.L
func laid(four bool, d Scratch, src, out []byte) bool { return true }

// isLog says that n is the number of the highest bit of v.
//
//lean:def n.toNat = Nat.log2 v.toNat
func isLog(v, n uint32) bool { return true }

// begins says that norm begins with r.
//
//lean:def ∀ k : Nat, k < r.data.size → r.data[k]! = count.data[k]!
func begins(count [256]uint32, r []uint32) bool { return true }

// eq says that a and b have the same bytes.
//
//lean:def a = b
func eq(a, b []byte) bool { return true }

// same says that d and e are the same.
//
//lean:def e = d
func same(d, e Scratch) bool { return true }

// logs says that TableLog is the same, or 11 if it was 0.
//
//lean:def e.TableLog = d.TableLog ∨ d.TableLog = 0 ∧ e.TableLog = 11
func logs(d, e Scratch) bool { return true }

// restored says that e is d with the table from before the last call.
//
//lean:def (pk% e).held = (pk% d).held.restored
func restored(d, e Scratch) bool { return true }

// transferred says that e is d with the table of s.
//
//lean:def (pk% e).held = (pk% d).held.transferred (pk% s).held
func transferred(d, s, e Scratch) bool { return true }

// holds says that a call may use prevTable.
//
//lean:def (pk% d).reuse ≠ .none ∧ (pk% d).prev.lens ≠ []
func holds(d Scratch) bool { return true }

// front is count[:n].
//
//lean:requires len(count) == 256 && n <= 256
//lean:ensures len(result) == int(n) && begins(count, result)
func front(count [256]uint32, n uint16) []uint32 { return slices.Clone(count[:n]) }

// buildCTableLog is the function that is proved in treego: see calls.lean.
//
//lean:trusted
//lean:requires s != nil && two(*s, in) && enough(*s, s.actualTableLog) && 1 <= s.actualTableLog && s.actualTableLog <= tableLogMax
//lean:ensures result == nil && s != nil && built(*old(s), *s, in) && s.actualTableLog <= old(s).actualTableLog
func (s *Scratch) buildCTableLog(in []byte) error { s.cTable = nil; return nil }

// write calls appendHeader, which is proved in fencgo: see calls.lean.
//
//lean:trusted
//lean:requires s != nil && two(*s, in) && coded(*s, in) && sized(*s) && len(s.Out) == 0
//lean:ensures s != nil && wrote(*old(s), *s) && (result == nil ==> headed(*s) && len(s.Out) <= 129) && (result == nil || result == ErrIncompressible)
func (s *Scratch) write(in []byte) error { s.Out = nil; return nil }

// compressor is compress1X or compress4X, which are proved in streamgo: see calls.lean.
//
//lean:trusted
//lean:requires s != nil && coded(*s, in) && len(in) <= BlockSizeMax && len(s.Out) <= 129
//lean:ensures s != nil && wrote(*old(s), *s) && (result1 == nil || result1 == ErrIncompressible)
//lean:ensures result1 == nil ==> streams(four, *s, old(s).Out, in, result0)
func (s *Scratch) compressor(in []byte, four bool) ([]byte, error) { s.Out = nil; return nil, nil }

// estTableSize estimates the size of a header. It is trusted to return, and to change nothing that the proof speaks of. Whatever it returns, the output is right.
//
//lean:trusted
//lean:requires s != nil && two(*s, in) && coded(*s, in)
//lean:ensures s != nil && same(*old(s), *s)
func (s *Scratch) estTableSize(in []byte) (int, error) { return 0, nil }

// minNewSize estimates the size of the output with a new table, and is trusted like estTableSize. Its table of logarithms is made with floating point, which go2lean does not have.
//
//lean:trusted
//lean:requires s != nil && len(s.count) == 256 && s.symbolLen <= 256 && 1 <= total && total <= BlockSizeMax
//lean:ensures s != nil && same(*old(s), *s)
func (s *Scratch) minNewSize(total int) int { return 0 }
