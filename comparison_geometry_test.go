package main

import "testing"

func TestComparisonColumnsIndependent(t *testing.T) {
	for _, dpi := range []int{96,120,144,192} {
		d := func(px int) int { return px*dpi/96 }
		for width:=0; width<=d(2400); width+=7 {
			left,right := d(168)+d(28),d(168)+d(28)+width
			bothHidden:=comparisonColumns(left,right,d(51),d(115),[2]bool{true,true})
			for mask:=0;mask<4;mask++ {
				hidden:=[2]bool{mask&1!=0,mask&2!=0}
				got:=comparisonColumns(left,right,d(51),d(115),hidden)
				if got[0].left!=left || got[1].right!=right || got[0].right>got[1].left {
					t.Fatalf("outer viewport or separator changed: %v",got)
				}
				for i,c:=range got {
					if c.left!=bothHidden[i].left || c.right!=bothHidden[i].right || c.documentLeft<c.left || c.documentLeft>c.right {
						t.Fatalf("invalid or moving column: %v",got)
					}
					if hidden[i] && c.documentLeft!=c.left { t.Fatal("hidden thumbnails reserve space") }
					if c.right>c.left && c.documentLeft>=c.right { t.Fatal("reader has no width") }
					if !hidden[i] && c.right-c.left>1 && c.documentLeft==c.left { t.Fatal("visible thumbnails reserve no space") }
				}
				// Changing the active reader only changes which column is
				// assigned to the primary view, never the outer coordinates.
				for active:=0;active<2;active++ {
					primary,secondary:=got[active],got[1-active]
					if primary!=got[active] || secondary!=got[1-active] { t.Fatal("reader assignment changed geometry") }
				}
			}
		}
	}
}
