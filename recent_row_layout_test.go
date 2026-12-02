package main

import "testing"

func TestRecentRowLines(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int) int { return n*dpi/96 }
		for height:=0;height<=d(60);height++ {
			nt,nb,pt,pb:=recentRowLines(height,d(5),d(3))
			if nt<0 || nb<nt || pt<nb || pb<pt || pb>height {
				t.Fatalf("bad row geometry DPI=%d height=%d: %d %d %d %d",dpi,height,nt,nb,pt,pb)
			}
			if height==d(54) && (nb-nt<d(18)||pb-pt<d(15)||nb-nt<=pb-pt) { t.Fatal("name and path hierarchy does not fit") }
		}
	}
}

func TestRecentRowIcon(t *testing.T) {
 for _,dpi:=range []int{96,120,144,192} {
  d:=func(n int)int{return n*dpi/96}
  for w:=0;w<d(350);w++ {
   size,inset:=recentRowIcon(w,d(54),d(28),d(9),d(36))
   if size<0||inset<0||inset>w||size>d(28)||size>0&&w-inset<d(36) {t.Fatalf("width=%d size=%d inset=%d",w,size,inset)}
  }
  if size,inset:=recentRowIcon(d(280),d(54),d(28),d(9),d(36));size!=d(28)||inset!=d(28)+d(9) {t.Fatal("normal gutter")}
 }
}

func TestCompactFilePanelWidth(t *testing.T) {
 if compactFilePanelWidth()!=226 {t.Fatal("unexpected five-button width")}
 for _,dpi:=range []int{96,120,144,192} {
  d:=func(n int)int{return n*dpi/96}
  for i:=0;i<fileIconCount;i++ {if d(fileIconInset+i*fileIconPitch)+d(fileIconWidth)>d(compactFilePanelWidth()-fileIconInset) {t.Fatalf("icon %d exceeds panel at %d DPI",i,dpi)}}
 }
}
