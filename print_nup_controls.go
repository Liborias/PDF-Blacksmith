package main

var printNUpChoices=[6]int{1,2,4,6,9,16}
func printNUpIconGrid(n int,landscape bool)(int,int,bool){
 m:=printPaperMetrics{paperW:600,paperH:840,offsetX:0,offsetY:0,areaW:600,areaH:840,dpiX:72,dpiY:72}
 if landscape{m.paperW,m.paperH=m.paperH,m.paperW;m.areaW,m.areaH=m.areaH,m.areaW}
 return printNUpGrid(m,n)
}
