package main

import "testing"

func TestThumbnailSwitchCount(t *testing.T) {
	for current:=-1;current<=100;current++ {
		for target:=0;target<=100;target++ {
			if thumbnailCountNeedsUpdate(current,target)!=(current!=target) {
				t.Fatalf("count %d -> %d",current,target)
			}
		}
	}
}

func TestThumbnailRestoredTop(t *testing.T) {
	for count:=0;count<=100;count++ {
		for visible:=0;visible<=25;visible++ {
			for saved:=-1;saved<=120;saved++ {
				got:=thumbnailRestoredTop(saved,count,visible)
				last:=max(0,count-max(1,visible))
				if got<0 || got>last || (saved>=0 && saved<=last && got!=saved) ||
					(saved>last && got!=last) || (saved<0 && got!=0) {
					t.Fatalf("saved=%d count=%d visible=%d top=%d",saved,count,visible,got)
				}
			}
		}
	}
}
