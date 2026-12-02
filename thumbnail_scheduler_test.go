package main

import "testing"

func TestThumbnailSchedulerRendererContract(t *testing.T) {
	for _,budget:=range []int64{0,thumbnailFrameEstimate(128)-1,thumbnailFrameEstimate(128),8<<20,32<<20} {
		for _,count:=range []int{0,1,6,40,124,125,300,600} {
			for _,desired:=range []int{24,128,256,400,640,900} {
				got:=thumbnailTargetPixels(budget,count,desired)
				if count==0 || budget<thumbnailFrameEstimate(128) {
					if got!=0 { t.Fatalf("unaffordable target %d",got) }
				} else if got<128 || got>640 || thumbnailFrameEstimate(got)>budget {
					t.Fatalf("invalid renderer request %d budget=%d count=%d",got,budget,count)
				}
			}
		}
	}
	if got:=thumbnailBudgetFor(1<<30,300);got!=thumbnailFrameEstimate(128)*300 { t.Fatalf("minimum demand %d",got) }
	if got:=thumbnailBudgetFor(32<<20,300);got!=2<<20 { t.Fatalf("reader share %d",got) }
	if got:=thumbnailBudgetFor(1<<30,10000);got!=32<<20 { t.Fatalf("ceiling %d",got) }
}

func TestThumbnailSchedulerFillsMissingBeforeSharpening(t *testing.T) {
	frames:=map[int]thumbnailCacheEntry{1:{128,thumbnailFrameEstimate(128)},2:{640,thumbnailFrameEstimate(640)},9:{640,thumbnailFrameEstimate(640)}}
	used:=frames[1].bytes+frames[2].bytes+frames[9].bytes
	budget:=thumbnailFrameEstimate(256)*4
	job:=planThumbnailJob([]int{1,2,3,4},frames,nil,used,budget,256)
	if job.page!=3 || job.pixels!=256 || len(job.evict)!=2 || job.evict[0]!=9 || job.evict[1]!=2 { t.Fatalf("plan %+v",job) }
}

func TestThumbnailSchedulerSkipsBlockedAndFailedCandidates(t *testing.T) {
	unit:=thumbnailFrameEstimate(128)
	frames:=map[int]thumbnailCacheEntry{2:{64,unit/2},3:{128,unit}}
	// Page 1 cannot fit, but replacing the cached lower-resolution
	// page 2 can. Page 4 must never restart after a renderer failure.
	job:=planThumbnailJob([]int{1,2,3,4},frames,map[int]bool{4:true},unit+unit/2,2*unit,128)
	if job.page!=2 || len(job.evict)!=0 { t.Fatalf("blocked candidate stopped queue: %+v",job) }
	frames[2]=thumbnailCacheEntry{128,unit}
	if got:=planThumbnailJob([]int{1,2,3,4},frames,map[int]bool{4:true},2*unit,2*unit,128);got.page!=0 { t.Fatalf("cache churn %+v",got) }
}

func TestThumbnailSchedulerConvergesAfterZoomAndScroll(t *testing.T) {
	visible:=make([]int,150)
	for i:=range visible { visible[i]=i+1 }
	budget:=thumbnailBudgetFor(1<<30,len(visible))
	frames:=map[int]thumbnailCacheEntry{1:{640,thumbnailFrameEstimate(640)},2:{640,thumbnailFrameEstimate(640)},999:{640,thumbnailFrameEstimate(640)}}
	used:=3*thumbnailFrameEstimate(640)
	for i:=0;i<=len(visible);i++ {
		job:=planThumbnailJob(visible,frames,nil,used,budget,640)
		if job.page==0 { break }
		for _,n:=range job.evict { used-=frames[n].bytes;delete(frames,n) }
		used-=frames[job.page].bytes
		frames[job.page]=thumbnailCacheEntry{job.pixels,thumbnailFrameEstimate(job.pixels)}
		used+=frames[job.page].bytes
		if used>budget { t.Fatalf("budget exceeded %d",used) }
	}
	for _,n:=range visible { if frames[n].bytes==0 { t.Fatalf("missing page %d",n) } }
	if job:=planThumbnailJob(visible,frames,nil,used,budget,640);job.page!=0 { t.Fatalf("did not settle %+v",job) }
	// Under memory pressure remove offscreen first, then lowest priority.
	trim:=thumbnailTrimPlan([]int{150,149},frames,used,2*thumbnailFrameEstimate(128))
	for _,n:=range trim { used-=frames[n].bytes;delete(frames,n) }
	if used>2*thumbnailFrameEstimate(128) || frames[150].bytes==0 || frames[149].bytes==0 { t.Fatal("trim lost priority pages") }
}

func TestThumbnailSchedulerRasterShape(t *testing.T) {
	for _, tc := range []struct{ target,w,h,bytes int; valid bool }{
		{128,128,90,128*90*4,true},
		{640,400,642,400*642*4,true},
		{128,1,1,4,true},
		{127,100,100,40000,false},
		{641,100,100,40000,false},
		{128,131,1,524,false},
		{128,0,50,0,false},
		{128,50,-1,0,false},
		{128,128,90,128*90*4-1,false},
		{128,128,90,128*90*4+4,false},
	} {
		if got := validThumbnailRaster(tc.target,tc.w,tc.h,tc.bytes); got != tc.valid { t.Fatalf("shape %+v: %t",tc,got) }
	}
}
