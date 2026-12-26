import TCB.Written
/-! What a reader makes of a header. -/
namespace Zstd.Written
open Zstd.Input Zstd.Huff
/-- What `readBack` in `Bridge/WrittenFacts.lean` proves: whatever comes behind the header, there is one list of weights that a reader can take from it, and one table log for them. With these
it has the lengths that the block is written with, and it goes on at the right byte. -/
def ReadBack : Prop := ∀ (dst new lens rest : List Nat) (L : Nat), Complete L lens → Appended dst new lens L → ∃ hdr ws, new = dst ++ hdr ∧
  Taken (hdr ++ rest) ws rest ∧ Whole L ws ∧ ws.map (length L) = lens ∧
  (∀ ws' rest', Taken (hdr ++ rest) ws' rest' → ws' = ws ∧ rest' = rest) ∧ ∀ L', Whole L' ws → L' = L
end Zstd.Written
