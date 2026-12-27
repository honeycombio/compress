import TCB.Literals
import TCB.Section
/-! A block: RFC 8878, 3.1.1.2 and 3.1.1.3. -/
namespace Zstd.Written
open Zstd.Seq Zstd.Dec Zstd.Input
/-- What a decoder keeps from one block to the next, but for the repeated offsets. -/
structure Keeps where
  tree : Tree
  tables : Part → Option Kept
/-- 3.1.1.2: "Last_Block", "Block_Type" and "Block_Size". -/
def top (last : Bool) (type size : Nat) : List Nat := le 3 (last.toNat + 2 * type + 8 * size)
/-- 3.1.1.3.2: `out` is the section of the sequences `l`. A decoder that had the tables `old` then has `new`. It ends the block, so nothing comes behind it. -/
def Section (l : List Num) (out : List Nat) (old new : Part → Option Kept) : Prop := l = [] ∧ out = [0] ∧ new = old ∨
  l ≠ [] ∧ ∃ k front stream, Front old l.length k front ∧ Says k l stream ∧ out = front ++ stream ∧ new = fun p => some (k p)
/-- `out` is a block of the sequences `l` and the literals `lits`, for a decoder that has `h`, and then has `h'`. Raw_Block and RLE_Block have no sequences: their bytes are here as literals
that no sequence takes. The reference decoder refuses a Compressed_Block of exactly 2^17 bytes before version 1.5.4, though the RFC allows it. The encoder can write one: issue #1456. -/
inductive Block (last : Bool) (h : Keeps) : (h' : Keeps) → (out : List Nat) → (l : List Num) → (lits : List Nat) → Prop
  | raw {lits} : lits.length ≤ 2 ^ 17 → Block last h h (top last 0 lits.length ++ lits) [] lits
  | rle {v n} : 0 < n → n ≤ 2 ^ 17 → Block last h h (top last 1 n ++ [v]) [] (List.replicate n v)
  | compressed {h' a b l lits} : (a ++ b).length ≤ 2 ^ 17 → Literals h.tree h'.tree a lits → Section l b h.tables h'.tables → Block last h h' (top last 2 (a ++ b).length ++ (a ++ b)) l lits
/-- `out` is a block of the literals `lits` alone, for each decoder that agrees with the encoder, and they agree afterwards. The tables for sequences stay. -/
def Alone (last : Bool) (d : Held) (dict : Option Held) (e : Held) (dict' : Option Held) (out lits : List Nat) : Prop :=
  ∀ h : Keeps, (d.standing dict).Agrees h.tree → ∃ h', Block last h h' out [] lits ∧ h'.tables = h.tables ∧ (e.standing dict').Agrees h'.tree
end Zstd.Written
