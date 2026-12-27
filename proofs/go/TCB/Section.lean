import TCB.Start
import TCB.Input
import TCB.Code
/-! The sequences section of a block: RFC 8878, 3.1.1.3.2, but for the count and the modes in front. -/
namespace Zstd.Written
open Zstd.Seq Zstd.Dec
/-- A table that a decoder keeps for a part: the one code of RLE_Mode, or a table log and probabilities. -/
inductive Kept | rle (code : Nat) | fse (L : Nat) (c : List Int)
def Kept.log : Kept → Nat | .rle _ => 0 | .fse L _ => L
/-- What the states of it say. `none` is a code that has no meaning. -/
def Kept.cell (p : Part) : Kept → Nat → Option Cell
  | .rle k, _ => (row p k).map fun r => ⟨0, 0, r.2, r.1⟩
  | .fse L c, u => let d := Fse.cell L c u; (row p d.sym).map fun r => ⟨d.bits, d.base, r.2, r.1⟩
/-- The three numbers of a sequence as they are written: how many literals, the length of the match, and Offset_Value, which can stand for a repeated offset. -/
structure Num where
  (ll ml off : Nat)
/-- What they mean behind `r`, for `lits` literals: the sequences, and the repeated offsets and the literals that are left. Nothing, if an offset is 0 or literals are missing. -/
def resolve : List Num → Prev → Nat → Option (List Seq × Prev × Nat)
  | [], r, lits => some ([], r, lits)
  | q :: l, r, lits => let (o, r') := offset q.off q.ll r
    if o = 0 ∨ lits < q.ll then none else (resolve l r' (lits - q.ll)).map fun x => (⟨q.ll, q.ml, o⟩ :: x.1, x.2)
/-- The codes that it has. -/
def Kept.Knows : Kept → Nat → Prop | .rle k, i => i = k | .fse _ c, i => i < c.length
/-- `T` is an encoder's table for the decoder's table `k`, and has the first `n` codes `f`. -/
inductive Suits (p : Part) (T : Enc.Table) (f : Nat → Nat) (n : Nat) : Kept → Prop
  | rle {i} : i < codes p → (∀ j, j < n → f j = i) → T.bits i = 0 → T.find i = 0 → Suits p T f n (.rle i)
  | fse {L c} : Fse.Valid L c → L ≤ (if p = .off then 8 else 9) → T.For L c → c.length ≤ codes p → (∀ j, j < n → f j < c.length ∧ c.getD (f j) 0 ≠ 0) → Suits p T f n (.fse L c)
/-- It has the right number of extra bits for each code. -/
def Explains (p : Part) (T : Enc.Table) (k : Kept) : Prop := ∀ i r, k.Knows i → row p i = some r → T.extra i = r.2
/-- For a decoder with the tables `k`, every state means something, and the bitstream `stream` says the sequences `l` and no more. -/
def Says (k : Part → Kept) (l : List Num) (stream : List Nat) : Prop := ∃ T : Part → Nat → Cell, (∀ p u, u < 2 ^ (k p).log → (k p).cell p u = some (T p u)) ∧
  ∀ prev lits q r left, resolve l prev lits = some (q, r, left) → ∃ s, sequences T (fun p => (k p).log) prev stream l.length lits = some (q, ⟨0, s, r, left⟩)
end Zstd.Written
