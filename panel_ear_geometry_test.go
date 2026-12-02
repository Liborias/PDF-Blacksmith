package main

import "testing"

func TestPanelEarShape(t *testing.T) {
	for width:=0;width<=100;width++ {
		for height:=0;height<=180;height++ {
			for _,dpi:=range []int{96,120,144,192} {
				d:=func(n int)int{return n*dpi/96}
				l,r:=panelEarShape(width,height,d(3),d(5),true),panelEarShape(width,height,d(3),d(5),false)
				if l.left!=0 || r.right!=width || l.right!=width-r.left || l.right<l.left || r.right<r.left ||
					l.radius!=r.radius || l.radius>min(height,l.right-l.left) || l.extension<=l.radius || r.extension<=r.radius {
					t.Fatalf("width=%d height=%d dpi=%d left=%+v right=%+v",width,height,dpi,l,r)
				}
			}
		}
	}
}

func TestPanelEarRootClosed(t *testing.T) {
	for mask:=0;mask<4;mask++ {
		group,visible:=mask&1!=0,mask&2!=0
		if got:=panelEarRootClosed(group,visible);got!=(!(visible && !group)) {
			t.Fatalf("group=%v visible=%v root=%v",group,visible,got)
		}
	}
}
