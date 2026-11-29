package main

import "testing"

func TestFooterSlotsNeverOverlap(t *testing.T) {
	for _, dpi := range []int{96,120,144,192} {
		d := func(n int) int { return n*dpi/96 }
		for _, mode := range []int{96,120,145} {
			for space := 0; space <= 1800; space++ {
				a := d(space)
				p := fitFooterSlots(a,d(8),d(mode),d(120),d(172),d(70),d(140),d(218))
				used,count := 0,0
				for _, w := range []int{p.mode,p.dirty,p.tool,p.help,p.status} {
					if w>0 { used+=w; count++ }
				}
				used+=max(0,count-1)*d(8)
				if used>a || p.status<min(a,d(140)) {
					t.Fatalf("overflow or lost status: space=%d dpi=%d plan=%+v",space,dpi,p)
				}
				if a>=d(140)+d(70)+d(8) && p.help<d(70) {
					t.Fatal("lost existing help slot")
				}
				if space>=900 && (p.mode==0 || p.dirty==0 || p.tool==0) {
					t.Fatal("wide layout did not restore metadata")
				}
			}
		}
	}
}

func TestStatusOnlyFooter(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int) int{return n*dpi/96}
		for _,tool:=range []int{0,172} {
			for space:=0;space<=2000;space++ {
				a:=d(space)
				p:=fitFooterSlots(a,d(8),0,d(120),d(tool),d(70),d(140),d(400))
				used,count:=0,0
				for _,w:=range []int{p.status,p.help,p.dirty,p.tool} {
					if w>0 {used+=w;count++}
				}
				used+=max(0,count-1)*d(8)
				if used>a || p.status<min(a,d(140)) || p.mode!=0 || tool==0 && p.tool!=0 {
					t.Fatalf("status-only footer overflow or duplicate: %+v",p)
				}
			}
		}
	}
}

func TestFooterDocumentStrip(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int)int{return n*dpi/96}
		for space:=0;space<=2000;space++ {
			available:=d(space)
			for mask:=0;mask<8;mask++ {
				has,multiple,compare:=mask&1!=0,mask&2!=0,mask&4!=0
				p:=fitFooterDocumentStrip(available,d(8),d(28),d(250),d(84),d(218),d(140),d(70),has,multiple,compare)
				used:=0
				for _,width:=range []int{p.name,p.close,p.list,p.location} {
					if width<0 { t.Fatal("negative width") }
					if width>0 { used+=width+d(8) }
				}
				if used!=p.used || available-p.used<min(available,d(140)) { t.Fatalf("lost status space: %+v",p) }
				if !has && p.used!=0 || !multiple && p.list!=0 || compare && (p.name!=0 || p.location!=0) { t.Fatalf("unexpected document metadata: %+v",p) }
				if has && space>=800 && (p.close==0 || multiple && p.list==0 || !compare && (p.name==0 || p.location==0)) { t.Fatalf("wide footer lost document controls: %+v",p) }
				remaining:=available-p.used
				s:=fitFooterSlots(remaining,d(8),0,d(120),d(172),d(70),d(140),d(400))
				total,n:=0,0
				for _,width:=range []int{s.status,s.help,s.dirty,s.tool} {
					if width>0 { total+=width;n++ }
				}
				if total+max(0,n-1)*d(8)+p.used>available { t.Fatal("combined footer overflow") }
			}
		}
	}
}
