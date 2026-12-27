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

func TestComparisonFooterLayout(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int)int{return n*dpi/96}
		for width:=0;width<=d(2400);width++ {
			p:=comparisonFooterLayout(width,d(4),d(29),d(6),d(162),d(54))
			end:=0
			for _,r:=range [][2]int{{p.previous,p.buttonWidth},{p.nameLeft,p.nameWidth},{p.locationLeft,p.locationWidth},{p.next,p.buttonWidth}} {
				if r[1]==0 { continue }
				if r[0]<end || r[0]+r[1]>width { t.Fatalf("overlap or out of bounds: width=%d plan=%+v",width,p) }
				end=r[0]+r[1]
			}
			if p.nameWidth>0 && (p.nameWidth<d(54)||p.locationWidth!=d(162)) { t.Fatal("name displaces navigation") }
			if width>=d(400) && (p.nameWidth==0 || p.buttonWidth==0) { t.Fatal("normal footer lost controls") }
		}
	}
}

func TestComparisonClickActivation(t *testing.T) {
	for mask:=0;mask<32;mask++ {
		left,inside,ready,busy,gesture:=mask&1!=0,mask&2!=0,mask&4!=0,mask&8!=0,mask&16!=0
		if got:=comparisonClickActivates(left,inside,ready,busy,gesture);got!=(mask==7) { t.Fatalf("mask %d: %v",mask,got) }
	}
}

func TestComparisonWheelReplay(t *testing.T) {
	for _, deferred := range []bool{false,true} {
		for _, same := range []bool{false,true} {
			if comparisonWheelReplayAllowed(deferred,same) != (!deferred || same) { t.Fatal("invalid deferred wheel policy") }
		}
	}
}

func TestComparisonLocalFits(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int)int{return n*dpi/96}; w:=2*d(4)+10*d(26)+d(54)+10*d(3); h:=d(32)+d(80)
		if !comparisonLocalFits(w,h,d(4),d(26),d(54),d(3),d(32),d(80)) || comparisonLocalFits(w-1,h,d(4),d(26),d(54),d(3),d(32),d(80)) || comparisonLocalFits(w,h-1,d(4),d(26),d(54),d(3),d(32),d(80)) {t.Fatal("local toolbar bounds")}
	}
}

func TestComparisonLocalMode(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int)int{return n*dpi/96}; h:=d(32)+d(80); full:=2*d(4)+10*d(26)+d(54)+10*d(3); compact:=2*d(4)+d(54)
		for _,c:=range []struct{w,h,want int}{{full,h,2},{full-1,h,1},{compact,h,1},{compact-1,h,0},{full,h-1,0}} {
			if got:=comparisonLocalMode(c.w,c.h,d(4),d(26),d(54),d(3),d(32),d(80));got!=c.want {t.Fatalf("dpi %d case %+v got %d",dpi,c,got)}
		}
	}
}

func TestComparisonSearchStep(t *testing.T) {
	for _,c:=range []struct{current,step,count,want int}{{-1,1,4,0},{-1,-1,4,3},{3,1,4,0},{0,-1,4,3},{0,1,0,-1},{0,1,1,0}} {if got:=comparisonSearchStep(c.current,c.step,c.count);got!=c.want {t.Fatalf("case %+v got %d",c,got)}}
}

func TestComparisonSingleFooter(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int)int{return n*dpi/96}
		for width:=0;width<=1200;width++ {
			slots,selection:=comparisonSingleFooter(d(width),d(4),d(3),d(23),d(54),d(76),d(38),d(84),d(78))
			end:=0
			for _,slot:=range append(slots[:],selection) {
				if slot.width==0 {continue}
				if slot.left<end || slot.left+slot.width>d(width) {t.Fatalf("dpi %d width %d slot %+v",dpi,width,slot)}
				end=slot.left+slot.width
			}
			if (slots[1].width>0)!=(slots[5].width>0) {t.Fatal("split search group")}
			if (slots[3].width>0)!=(slots[4].width>0) {t.Fatal("split arrows")}
		}
	}
}

func TestComparisonSurfaceCameraMatches(t *testing.T) {
 if !comparisonSurfaceCameraMatches(2,2,1.5,1.5,12,12,40,40) {t.Fatal("identical camera rejected")}
 for _,c:=range []struct{page int;zoom,x,y float64}{{3,1.5,12,40},{2,2,12,40},{2,1.5,13,40},{2,1.5,12,41}} {if comparisonSurfaceCameraMatches(2,c.page,1.5,c.zoom,12,c.x,40,c.y) {t.Fatalf("different camera accepted: %+v",c)}}
}

func TestComparisonSearchFooter(t *testing.T) {
 for _,dpi:=range []int{96,120,144,192} {
  d:=func(n int)int{return n*dpi/96}
  for w:=0;w<=1200;w++ {for state:=0;state<4;state++ {
   query,matches:=state&1!=0,state&2!=0
   slots,sel:=comparisonSearchFooter(d(w),d(4),d(3),d(23),d(54),d(112),d(38),d(84),d(78),query,matches)
   end:=0
   for _,i:=range []int{0,1,5,2,3,4,6,7,8,9} {p:=slots[i];if p.width==0{continue};if p.left<end||p.left+p.width>d(w){t.Fatalf("overlap width %d state %d",w,state)};end=p.left+p.width}
   if sel.width>0 && (sel.left<end||sel.left+sel.width>d(w)){t.Fatal("selection overlap")}
   if !query && slots[5].width!=0 || !matches && (slots[3].width!=0||slots[4].width!=0) {t.Fatal("inactive control")}
   if slots[5].width>0 && slots[1].left+slots[1].width!=slots[5].left {t.Fatal("detached clear")}
  }}
 }
}


func TestComparisonGroupEarFit(t *testing.T) {
 for _,dpi:=range []int{96,120,144,192} {
  d:=func(n int)int{return n*dpi/96}
  h:=d(10)+d(36)+d(40)
  if !comparisonGroupEarFits(d(12),h,d(12),d(10),d(36),d(40)) || comparisonGroupEarFits(d(12)-1,h,d(12),d(10),d(36),d(40)) || comparisonGroupEarFits(d(12),h-1,d(12),d(10),d(36),d(40)) {t.Fatal("group ear fit boundary")}
 }
}


func TestComparisonDocumentLabels(t *testing.T){
 paths:=[]string{`C:\Users\Libor\Downloads\PDF32000_2008.pdf`,`G:\.shortcut-targets-by-id\long\Průvodce.pdf`,`C:\A\same.pdf`,`D:\B\SAME.pdf`,`D:\B\SAME.pdf`}
 want:=[]string{"PDF32000_2008.pdf","Průvodce.pdf","same.pdf · C:/A","SAME.pdf · D:/B","SAME.pdf · D:/B (2)"}
 got:=comparisonDocumentLabels(paths)
 if len(got)!=len(want){t.Fatal(got)}
 for i:=range want{if got[i]!=want[i]{t.Fatal(i,got[i],want[i])}}
}
