package main

import "testing"

func TestComparisonColumnsIndependent(t *testing.T) {
	for _, dpi := range []int{96,120,144,192} {
		d := func(px int) int { return px*dpi/96 }
		for width:=0; width<=d(2400); width+=7 {
			left,right := d(168)+d(28),d(168)+d(28)+width
			bothHidden:=comparisonColumns(left,right,d(51),d(115),d(28),[2]bool{true,true})
			for mask:=0;mask<4;mask++ {
				hidden:=[2]bool{mask&1!=0,mask&2!=0}
				got:=comparisonColumns(left,right,d(51),d(115),d(28),hidden)
				if got[0].left!=left || got[1].right!=right || got[0].right>got[1].left {
					t.Fatalf("outer viewport or separator changed: %v",got)
				}
				for i,c:=range got {
					if c.left!=bothHidden[i].left || c.right!=bothHidden[i].right || c.documentLeft<c.left || c.documentLeft>c.right {
						t.Fatalf("invalid or moving column: %v",got)
					}
					if c.railLeft<c.left || c.railLeft>c.documentLeft || c.documentLeft-c.railLeft!=bothHidden[i].documentLeft-bothHidden[i].railLeft { t.Fatal("invalid rail") }
					if hidden[i] && c.railLeft!=c.left { t.Fatal("hidden thumbnails reserve space") }
					if c.right>c.left && c.documentLeft>=c.right { t.Fatal("reader has no width") }
					if c.right-c.documentLeft<(c.right-c.left)/2 { t.Fatal("reader too narrow") }
					budget:=c.right-c.left-(c.documentLeft-c.railLeft)-max(1,(c.right-c.left)/2)
					if !hidden[i] && budget>0 && c.railLeft==c.left { t.Fatal("visible thumbnails reserve no space") }
				}
				// Toggling either reader cannot alter the other column.
				for active:=0;active<2;active++ {
					changed:=hidden
					changed[1-active]=!changed[1-active]
					other:=comparisonColumns(left,right,d(51),d(115),d(28),changed)
					if other[active]!=got[active] { t.Fatal("other reader changed geometry") }
				}
			}
		}
	}
}

func TestComparisonThumbOverlay(t *testing.T) {
	for mask:=0;mask<4;mask++ {
		manual:=[2]bool{mask&1!=0,mask&2!=0}
		for bits:=0;bits<4;bits++ {
			available:=[2]bool{bits&1!=0,bits&2!=0}
			if got:=comparisonHiddenThumbs(manual,available,true);got!=([2]bool{true,true}) { t.Fatal("overlay leaked thumbnail") }
			expanded:=expandComparisonThumbs(manual,available)
			if comparisonNeedsExpansion(expanded,available) { t.Fatal("available thumbnails still hidden") }
			if comparisonNeedsExpansion(manual,available)!=(mask&bits!=0) { t.Fatal("wrong expand action") }
			for i:=range manual {
				if !available[i] && expanded[i]!=manual[i] { t.Fatal("unavailable reader state overwritten") }
				if comparisonHiddenThumbs(manual,available,false)[i]!=(manual[i]||!available[i]) { t.Fatal("restore lost state") }
			}
		}
	}
}
