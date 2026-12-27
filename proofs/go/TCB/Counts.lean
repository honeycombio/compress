import TCB.Input
import TCB.Values
/-! What zstd's `normalizeCountMax` and `writeCount` promise: probabilities for the codes that were counted, and their description in the file. -/
namespace Zstd.Written
open Zstd.Fse
/-- The sum of the first `n` values. -/
def upto (f : Nat → Nat) : Nat → Nat
  | 0 => 0
  | n + 1 => upto f n + f n
/-- All cells are shared out: `p` has the probabilities for the counts in `f`. -/
def Shared (L n : Nat) (f : Nat → Nat) (p : Nat → Int) : Prop := (∀ j, j < n → (p j = 0 ↔ f j = 0) ∧ -1 ≤ p j) ∧ upto (fun j => cells (p j)) n = 2 ^ L

end Zstd.Written

open Go2Lean Zstd.Written Zstd.Fse
namespace Bridge.Sharing
/-- The count of a symbol, and its probability. -/
abbrev ct (c : Slice UInt32) (j : Nat) : Nat := (c.data[j]!).toNat
abbrev pb (p : Slice Int16) (j : Nat) : Int := (p.data[j]!).toInt

/-- All cells are shared out. -/
def Done (cnt : Slice UInt32) (len : UInt16) (l : UInt8) (nm : Slice Int16) : Prop := Shared l.toNat len.toNat (ct cnt) (pb nm)

end Bridge.Sharing

namespace Bridge.Writing
/-- The probabilities of the symbols. -/
abbrev pl (nm : Slice Int16) (len : UInt16) : List Int := (nm.data.toList.map (·.toInt)).take len.toNat
/-- What `writeCount` needs: probabilities for a table of 32 to 512 cells, the last of which is used. -/
def Table (nm : Slice Int16) (len : UInt16) (l : UInt8) : Prop := nm.data.size = 256 ∧ 1 ≤ len.toNat ∧ len.toNat ≤ 53 ∧ Valid l.toNat (pl nm len) ∧ (pl nm len).getLast?.getD 0 ≠ 0
/-- `new` is `old` and the table, and nothing more. -/
def Tabled (nm : Slice Int16) (len : UInt16) (l : UInt8) (old new : Slice UInt8) : Prop :=
  ∃ bytes, nb new = nb old ++ bytes ∧ Zstd.Input.Probabilities bytes l.toNat (pl nm len) bytes.length ∧ bytes.length ≤ len.toNat * l.toNat / 8 + 5

end Bridge.Writing
