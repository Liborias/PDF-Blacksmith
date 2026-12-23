package main

import (
 "bytes"
 "encoding/json"
 "os"
 "math"
 "reflect"
 "testing"
)

func TestPrintNUpGridAndPlacement(t *testing.T){
 for _,m:=range []printPaperMetrics{
  {2481,3509,40,60,2401,3389,300,300},
  {3509,2481,60,40,3389,2401,300,300},
  {4961,1755,80,30,4801,1695,600,150}, // physical portrait despite pixel aspect
 }{
  for _,n:=range []int{1,2,4,6,9,16}{
   dims:=make([][2]float64,2*n+1)
   for i:=range dims{if i%2==0{dims[i]=[2]float64{595,842}}else{dims[i]=[2]float64{842,595}}}
   plan,ok:=planPrintNUp(m,dims,printScaleSettings{},n)
   if !ok||plan.columns*plan.rows!=n||len(plan.sides)!=3{t.Fatal(m,n,plan,ok)}
   portrait:=float64(m.paperW)/float64(m.dpiX)<=float64(m.paperH)/float64(m.dpiY)
   if n==2||n==6{if (plan.rows>plan.columns)!=portrait{t.Fatal("physical orientation",m,n)}}
   count:=0
   for k,side:=range plan.sides{
    want:=n;if k==2{want=1}
    if len(side.cells)!=want{t.Fatal("last side",n,k)}
    for _,cell:=range side.cells{
     p,b:=cell.placement,cell.bounds
     if cell.index!=count||b.left<0||b.top<0||b.right>m.areaW||b.bottom>m.areaH||b.right<=b.left||b.bottom<=b.top{t.Fatal(cell)}
     if p.x<b.left||p.y<b.top||p.x+p.width>b.right||p.y+p.height>b.bottom||p.paperX!=m.offsetX+p.x||p.paperY!=m.offsetY+p.y{t.Fatal("cell clipping or origin",cell)}
     if printPlacementClipped(m,p)||p.rasterPixels<400||p.rasterPixels>4096{t.Fatal(cell)}
     for _,other:=range side.cells{
      if other.index!=cell.index&&max(b.left,other.bounds.left)<min(b.right,other.bounds.right)&&max(b.top,other.bounds.top)<min(b.bottom,other.bounds.bottom){t.Fatal("overlap")}
     }
     count++
    }
   }
   if count!=len(dims)||plan.sides[2].cells[0].bounds!=plan.sides[0].cells[0].bounds{t.Fatal("sequence or partial side")}
   last:=plan.sides[0].cells[n-1].bounds
   if last.right!=m.areaW||last.bottom!=m.areaH{t.Fatal("lost edge pixels")}
  }
 }
}
func TestPrintNUpSingleCompatibility(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 dims:=[][2]float64{{72,144},{1200,144},{595,842}}
 for _,settings:=range []printScaleSettings{{mode:printScaleFit},{mode:printScaleActual},{mode:printScaleCustom,percent:125}}{
  old,ok:=planPrintPagesScaled(m,dims,settings)
  plan,ok2:=planPrintNUp(m,dims,settings,1)
  if !ok||!ok2||len(plan.sides)!=len(old){t.Fatal("single failed")}
  for i,s:=range plan.sides{if len(s.cells)!=1||s.cells[0].placement!=old[i]||s.cells[0].index!=i{t.Fatal("single changed",s,old[i])}}
 }
}
func TestPrintNUpRejectInvalid(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 dims:=[][2]float64{{595,842}}
 for _,n:=range []int{-1,0,3,5,8,17,1000000}{if _,ok:=planPrintNUp(m,dims,printScaleSettings{},n);ok{t.Fatal(n)}}
 for _,s:=range []printScaleSettings{{mode:printScaleActual},{mode:printScaleCustom,percent:50},{mode:99}}{if _,ok:=planPrintNUp(m,dims,s,4);ok{t.Fatal(s)}}
 for _,d:=range [][][2]float64{nil,{{595,842},{0,1}},{{math.NaN(),842}},{{595,math.Inf(1)}}}{if p,ok:=planPrintNUp(m,d,printScaleSettings{},4);ok||len(p.sides)!=0{t.Fatal("partial plan accepted",d)}}
 m.areaW=1
 if _,ok:=planPrintNUp(m,dims,printScaleSettings{},16);ok{t.Fatal("empty cell")}
}

func TestPrintNUpGapsGeometry(t *testing.T){
 for _,m:=range []printPaperMetrics{
  {2481,3509,40,60,2401,3389,300,300},
  {3509,2481,60,40,3389,2401,300,300},
  {4961,1755,80,30,4801,1695,600,150},
  {1755,4961,30,80,1695,4801,150,600},
 }{
  for _,n:=range []int{1,2,4,6,9,16}{
   dims:=make([][2]float64,n+1)
   for i:=range dims{dims[i]=[2]float64{595,842};if i%2==1{dims[i]=[2]float64{842,595}}}
   legacy,ok:=planPrintNUp(m,dims,printScaleSettings{},n)
   zero,ok2:=planPrintNUpWithGaps(m,dims,printScaleSettings{},n,printNUpGaps{})
   if !ok||!ok2||!reflect.DeepEqual(legacy,zero){t.Fatal("zero changed plan",m,n)}
   for slot,c:=range zero.sides[0].cells{if c.bounds!=printNUpCellBounds(m,zero.columns,zero.rows,slot){t.Fatal("zero changed legacy bounds",slot)}}
   if n==1{continue}
   for _,gaps:=range []printNUpGaps{{4,7.5},{0,8},{9,0},{.01,.01}}{
    plan,ok:=planPrintNUpWithGaps(m,dims,printScaleSettings{},n,gaps)
    if !ok||len(plan.sides)!=2||plan.gaps!=gaps||len(plan.sides[1].cells)!=1{t.Fatal(m,n,gaps)}
    p,ok:=printPlanPlacements(plan,len(dims))
    if !ok||!validPrintSpoolPlan(m,plan,p,len(dims)){t.Fatal("spool validation",n,gaps)}
    if _,ok:=planPrintPreviewSide(plan,0,len(dims));!ok{t.Fatal("preview requests")}
    if _,ok:=planPrintPreviewSide(plan,1,len(dims));!ok{t.Fatal("partial preview requests")}
    cells:=plan.sides[0].cells
    dx,dy:=int(math.Round(gaps.xMM*float64(m.dpiX)/25.4)),int(math.Round(gaps.yMM*float64(m.dpiY)/25.4))
    if cells[0].bounds.left!=0||cells[0].bounds.top!=0||cells[n-1].bounds.right!=m.areaW||cells[n-1].bounds.bottom!=m.areaH{t.Fatal("outer margins changed")}
    if plan.sides[1].cells[0].bounds!=cells[0].bounds{t.Fatal("partial side changed lattice")}
    for i,c:=range cells{
     b:=c.bounds
     if b.right<=b.left||b.bottom<=b.top||b.left<0||b.top<0||b.right>m.areaW||b.bottom>m.areaH{t.Fatal("invalid cell",c)}
     if i%plan.columns>0&&b.left-cells[i-1].bounds.right!=dx{t.Fatal("horizontal gutter",n,gaps)}
     if i>=plan.columns&&b.top-cells[i-plan.columns].bounds.bottom!=dy{t.Fatal("vertical gutter",n,gaps)}
     v,ok:=printNUpVisibleBounds(m,c)
     if !ok||v.right-v.left!=c.placement.width||v.bottom-v.top!=c.placement.height{t.Fatal("placement clipped",c)}
    }
    // Reject a geometry mutation even if the flat placement projection is intact.
    original:=plan.sides[0].cells[0].bounds
    plan.sides[0].cells[0].bounds.right--
    if validPrintSpoolPlan(m,plan,p,len(dims)){t.Fatal("mutated bounds")}
    plan.sides[0].cells[0].bounds=original
    plan.gaps=printNUpGaps{-1,0}
    if validPrintSpoolPlan(m,plan,p,len(dims)){t.Fatal("invalid gap metadata")}
   }
  }
 }
}
func TestPrintNUpGapsRejectInvalid(t *testing.T){
 m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
 dims:=[][2]float64{{595,842}}
 for _,g:=range []printNUpGaps{{-1,0},{0,-1},{math.NaN(),0},{0,math.Inf(1)},{math.MaxFloat64,0},{0,10000},{10000,0}}{
  if p,ok:=planPrintNUpWithGaps(m,dims,printScaleSettings{},4,g);ok||len(p.sides)!=0{t.Fatal("invalid gap",g)}
 }
 if _,ok:=planPrintNUpWithGaps(m,dims,printScaleSettings{},1,printNUpGaps{1,0});ok{t.Fatal("one-up gap")}
 // Two pages in a physical portrait grid: only vertical gap applies.
 p,ok:=planPrintNUpWithGaps(m,dims,printScaleSettings{},2,printNUpGaps{10000,2})
 if !ok||p.columns!=1||p.sides[0].cells[0].bounds.right!=m.areaW{t.Fatal("unused axis should not consume space")}
 if _,ok:=planPrintNUpWithGaps(m,dims,printScaleSettings{mode:printScaleActual},4,printNUpGaps{1,1});ok{t.Fatal("incompatible scale")}
 if _,_,ok:=planVerifiedPrintNUpWithGaps(m,dims,printScaleSettings{},4,printNUpSessionProof{},printNUpGaps{1,1});ok{t.Fatal("missing proof")}
 // Boundary case: 10 px, 4 cells, 2 px per gap leaves 4 single pixels.
 if x,ok:=printNUpAxisGap(10,4,254,0.2);!ok||x!=2{t.Fatal("exact fit",x,ok)}
 if _,ok:=printNUpAxisGap(10,4,254,0.3);ok{t.Fatal("zero-width cells")}
}

// The same source bytes and JSON are consumed by the C5 acceptance case.
func printPDFReferenceSnapshot(t *testing.T) printPDFSnapshot {
	t.Helper()
	s := printPDFSnapshot{
		path: "testdata/print_pdf_v1/source.pdf",
		layout: printPDFLayout{format: 1, landscape: true, perSide: 4},
		forms: true, colors: pdfConversion{mode: "gray", grayProfile: "gamma22", proofDPI: 150},
	}
	var err error
	s.original, err = os.Stat(s.path)
	if err != nil {
		t.Fatal(err)
	}
	for i, rotation := range []int{0, 90, 180, 270, 0} {
		draft := 0
		if i == 4 {
			draft = 90
		}
		page, geo := printPDFSample(i+1, rotation, draft, 1, [4]float64{10, 20, 410, 620})
		geo.boxes[0] = readerGeometryBox{[4]float64{3, 18, 419, 628}, true}
		s.pages = append(s.pages, page)
		s.geometry = append(s.geometry, geo)
		s.positions = append(s.positions, i)
	}
	return s
}

func TestPrintNUpPDFReferenceV1(t *testing.T) {
	s := printPDFReferenceSnapshot(t)
	shown, ok := s.layout.preview(s.pages, s.positions, s.geometry, s.scale, s.gaps)
	if !ok {
		t.Fatal("invalid 4+1 plan")
	}
	got, err := s.encode(shown)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/print_pdf_v1/request.json")
	if err != nil {
		t.Fatal(err)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, want); err != nil || !bytes.Equal(compact.Bytes(), got) {
		t.Fatalf("C5 reference changed: %v\n%s", err, got)
	}
}
